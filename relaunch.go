//go:build !js

package mygo

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo/internal/appimage"
	"github.com/egoist/mygo/internal/fsretry"
	"github.com/egoist/mygo/internal/updatehook"
)

// startExe is the executable the app started from. On Linux, os.Executable
// reports the old file once an update replaced it.
var startExe, _ = os.Executable()

// relaunchNow starts the app again; it runs after the quit sequence.
func relaunchNow() {
	args := relaunchArguments()
	if launchedByDev() {
		devRelaunch(App.relaunchArgs)
	}
	if runtime.GOOS == "darwin" && (relaunchStaged(args) || openBundle(args)) {
		return
	}
	// The executable the app started from, which an update may have
	// replaced; of an AppImage, the AppImage, as the image it was mounted
	// from goes once the app exits, and an update replaced the file.
	exe := startExe
	if p := appimage.Path(startExe); p != "" {
		exe = p
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = startDir
	if runtime.GOOS != "windows" {
		// GUI executables on Windows have no standard streams to pass on.
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	}
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}

// devRelaunch exits for `mygo dev` to start the build again, with args
// unless they are nil, which it reads from the file that
// MYGO_DEV_RELAUNCH names.
func devRelaunch(args []string) {
	if args != nil {
		if devRelaunchFile == "" {
			log.Print("mygo: this mygo dev cannot pass Relaunch's arguments to the build; update it")
		} else if err := os.WriteFile(devRelaunchFile, devRelaunchData(args), 0o600); err != nil {
			log.Printf("mygo: cannot pass Relaunch's arguments to mygo dev: %v", err)
		}
	}
	os.Exit(devRelaunchCode)
}

// devRelaunchData is what devRelaunch writes: each argument, ended with
// a NUL byte, which no argument holds.
func devRelaunchData(args []string) []byte {
	var b []byte
	for _, a := range args {
		b = append(append(b, a...), 0)
	}
	return b
}

// relaunchStaged asks the update that package updates staged, if the app links
// it and has one, to open the app once it has installed itself, with args,
// reporting whether it did.
func relaunchStaged(args []string) bool {
	f := updatehook.RelaunchStaged.Load()
	return f != nil && (*f)(args)
}

// openBundle starts the app bundle again through Launch Services, as the
// Dock does, with args, reporting whether it did. A child of this process would stay
// in this instance's coalition, which has no app once this instance exits:
// when an app that the new instance started quits, as one a terminal's
// shell ran, loginwindow takes the coalition's other processes for that
// app's and ends them with SIGTERM.
func openBundle(args []string) bool {
	exe := startExe
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if !strings.HasSuffix(bundle, ".app") {
		return false
	}
	// -n: this instance still runs, and would only be brought forward.
	open := []string{"-n", bundle}
	if len(args) > 0 {
		open = append(append(open, "--args"), args...)
	}
	return exec.Command("/usr/bin/open", open...).Run() == nil
}

// startCleaningUpdateLeftovers cleans them in the background, for Run. It
// reads startExe before starting the goroutine: tests that replace
// startExe would race with it.
func startCleaningUpdateLeftovers() { go cleanUpdateLeftovers(startExe) }

// cleanUpdateLeftovers removes what an update could not remove while the
// previous version ran (Windows keeps running executables). A version that
// an update relaunched starts while the one that installed it still quits, and
// its executable stays in use until then: fsretry waits for it for a few
// seconds, and what is left is removed the next time the app starts. An
// app built without updates installed none: what looks like a leftover
// beside it is someone else's.
func cleanUpdateLeftovers(exe string) {
	if runtime.GOOS == "darwin" || exe == "" || !updatehook.Updates.Load() {
		return
	}
	// What an update of the AppImage left next to it when the app was
	// stopped in the middle of it (updates' workPattern).
	if p := appimage.Path(exe); p != "" {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			p = real
		}
		// By prefix, not a pattern: the user names the AppImage.
		dir, prefix := filepath.Dir(p), "."+filepath.Base(p)+".update-"
		entries, _ := readDirBounded(dir)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), prefix) {
				_ = os.RemoveAll(filepath.Join(dir, e.Name()))
			}
		}
		return
	}
	// Not filepath.Glob, which reads the whole folder however long its
	// listing goes on (readDirBounded).
	dir := filepath.Dir(exe)
	entries, _ := readDirBounded(dir)
	for _, e := range entries {
		if isUpdateLeftover(e.Name(), os.Getpid()) {
			p := filepath.Join(dir, e.Name())
			_ = fsretry.RetryInUse(func() error { return os.RemoveAll(p) })
		}
	}
}

// isUpdateLeftover reports whether name is one that swapFiles gives an
// entry it moves aside, .<name>.old-<pid>, of a process other than pid:
// other entries beside the executable belong to whoever made them.
func isUpdateLeftover(name string, pid int) bool {
	i := strings.LastIndex(name, ".old-")
	if i < 2 || name[0] != '.' {
		return false
	}
	digits := name[i+len(".old-"):]
	if digits == "" || len(digits) > 10 {
		return false
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return false
		}
	}
	return digits != strconv.Itoa(pid)
}
