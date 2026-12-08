//go:build windows

package d3d11

import (
	"errors"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/internal/gpu/d3d11/device"
	"github.com/egoist/mygo/internal/gpu/gputest"
	"github.com/egoist/mygo/internal/wait"
)

// emptyPool releases the device in the pool, which another test left, and has
// the test restore what it replaces.
func emptyPool(t *testing.T) {
	t.Helper()
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	devices.Lock()
	k := devices.parked
	devices.parked = nil
	devices.Unlock()
	if k != nil {
		k.free()
	}
	gone, hardware, adapter := deviceRemoved, newDeviceOnGPU, defaultLUID
	t.Cleanup(func() { deviceRemoved, newDeviceOnGPU, defaultLUID = gone, hardware, adapter })
}

// pooledKit returns the device a released renderer left in the pool, which
// the test then edits as if it came from another kind of device.
func pooledKit(t *testing.T) *sharedDevice {
	t.Helper()
	newRendererOrSkip(t).Release()
	devices.Lock()
	defer devices.Unlock()
	if devices.parked == nil {
		t.Fatal("the device did not go to the pool")
	}
	return devices.parked
}

func setKit(k *sharedDevice, warp bool, luid uint64) {
	devices.Lock()
	k.warp, k.luid = warp, luid
	devices.Unlock()
}

func newRendererOrSkip(t *testing.T) *Renderer {
	t.Helper()
	r, err := New(hiddenWindow(t, 64, 64))
	if err != nil {
		t.Skip("no Direct3D 11:", err)
	}
	return r
}

// Renderers made and released one after the other make one device and one
// set of shaders.
func TestDevicePoolReusesTheDevice(t *testing.T) {
	emptyPool(t)
	made0, shaders := devicesMade.Load(), shadersMade.Load()
	for i := range 4 {
		r := newRendererOrSkip(t)
		// The adapter's LUID is read from the device: the default adapter's
		// for a device the GPU made (not checked for WARP, which may come from
		// another adapter). A wrong slot or layout would turn the reuse of a
		// GPU's device off without a word.
		if r.luid == 0 {
			t.Errorf("round %d: the device's adapter has no LUID", i)
		} else if def, ok := defaultLUID(); !r.warp && (!ok || def != r.luid) {
			t.Errorf("round %d: LUID %#x of the device's adapter, %#x (%v) of the default adapter", i, r.luid, def, ok)
		}
		r.Release()
	}
	if n := devicesMade.Load() - made0; n != 1 {
		t.Errorf("%d devices made for 4 renderers one after the other, want 1", n)
	}
	if n := shadersMade.Load() - shaders; n != 1 {
		t.Errorf("%d sets of shaders made for 4 renderers one after the other, want 1", n)
	}
}

// A renderer that takes the device of another draws as one with a device of
// its own. The references held on the pooled device stay the same round
// after round: they count what the device is held by in public, the swap
// chain and the composition objects among others, so a renderer that
// leaked one of those, as it could not before the device stayed alive,
// would add to them. The children of the device that hold it internally
// (textures, views, buffers) do not show in the count, and that the
// device goes back only after everything is released, not before, is not
// checked here.
func TestDevicePoolKeepsNothingOfAWindow(t *testing.T) {
	emptyPool(t)
	s := gputest.BorderedCardScene(false)
	var refs []uintptr
	for i := range 4 {
		r, err := New(hiddenWindow(t, s.Width, s.Height))
		if err != nil {
			t.Skip("no Direct3D 11:", err)
		}
		if err := r.draw(s); err != nil {
			t.Fatal(err)
		}
		pix, stride := r.readBack(t)
		gputest.CompareStraightEdges(t, "d3d11-pooled-device", pix, stride, s)
		r.Release()
		devices.Lock()
		k := devices.parked
		devices.Unlock()
		if k == nil {
			t.Fatalf("round %d: the device did not go to the pool", i)
		}
		call(k.device, 1) // AddRef
		refs = append(refs, call(k.device, release))
	}
	for _, n := range refs[2:] {
		if n != refs[1] {
			t.Errorf("references of the pooled device after each round: %v, want the same from the second on", refs)
			break
		}
	}
}

// A device that was removed makes a new one, in the pool or as it is released.
func TestDevicePoolDropsARemovedDevice(t *testing.T) {
	emptyPool(t)
	made0 := devicesMade.Load()
	r := newRendererOrSkip(t)
	deviceRemoved = func(*sharedDevice) bool { return true }
	r.Release() // removed as it is released: not kept
	devices.Lock()
	kept := devices.parked != nil
	devices.Unlock()
	if kept {
		t.Error("a removed device went to the pool")
	}
	deviceRemoved = func(*sharedDevice) bool { return false }
	newRendererOrSkip(t).Release() // kept
	deviceRemoved = func(*sharedDevice) bool { return true }
	newRendererOrSkip(t).Release() // removed while in the pool: made anew, and not kept
	if n := devicesMade.Load() - made0; n != 3 {
		t.Errorf("%d devices made, want 3 (none was reused)", n)
	}
}

// The renderers alive at once share one device, which goes to the pool, held
// by none, when the last is released: one device for the three.
func TestDevicePoolHoldsOne(t *testing.T) {
	emptyPool(t)
	made0 := devicesMade.Load()
	a, b := newRendererOrSkip(t), newRendererOrSkip(t)
	a.Release()
	b.Release()
	newRendererOrSkip(t).Release() // takes the one in the pool
	if n := devicesMade.Load() - made0; n != 1 {
		t.Errorf("%d devices made for two renderers alive at once and one after them, want 1", n)
	}
}

// A renderer made while a device of WARP is in the pool, and the GPU can make a
// device, takes the GPU's, and the device of WARP is released.
func TestDevicePoolPrefersTheGPU(t *testing.T) {
	emptyPool(t)
	k := pooledKit(t)
	setKit(k, true, 0)
	hardwareTried := 0
	newDeviceOnGPU = func() (*device.Lease, error) {
		hardwareTried++
		return newDevice() // stands for the GPU's device
	}
	made0 := devicesMade.Load()
	r := newRendererOrSkip(t)
	if hardwareTried != 1 {
		t.Errorf("the GPU was tried %d times, want 1", hardwareTried)
	}
	if n := devicesMade.Load() - made0; n != 1 {
		t.Errorf("%d devices made, want the GPU's (1)", n)
	}
	if r.warp {
		t.Error("the renderer has WARP, though the GPU made a device")
	}
	devices.Lock()
	left := devices.parked
	devices.Unlock()
	if left != nil {
		t.Error("the device of WARP is still in the pool")
	}
	r.Release()
}

// Without a GPU, a renderer takes the device of WARP from the pool.
func TestDevicePoolTakesWARPWhenThereIsNoGPU(t *testing.T) {
	emptyPool(t)
	k := pooledKit(t)
	setKit(k, true, 0)
	newDeviceOnGPU = func() (*device.Lease, error) { return nil, errors.New("no GPU") }
	made0 := devicesMade.Load()
	r := newRendererOrSkip(t)
	if n := devicesMade.Load() - made0; n != 0 {
		t.Errorf("%d devices made, want the pooled WARP's", n)
	}
	r.Release()
}

// A device of the GPU is taken while its adapter is the default one.
func TestDevicePoolKeepsTheGPUWhileItIsTheDefault(t *testing.T) {
	emptyPool(t)
	for _, tc := range []struct {
		name string
		luid uint64
		ok   bool
		made int32
	}{{"the default", 7, true, 0}, {"another is the default", 8, true, 1}, {"the default is unknown", 0, false, 1}} {
		k := pooledKit(t)
		setKit(k, false, 7)
		defaultLUID = func() (uint64, bool) { return tc.luid, tc.ok }
		made0 := devicesMade.Load()
		r := newRendererOrSkip(t)
		if n := devicesMade.Load() - made0; n != tc.made {
			t.Errorf("%s: %d devices made, want %d", tc.name, n, tc.made)
		}
		r.Release()
		emptyPoolNow()
	}
}

func emptyPoolNow() {
	devices.Lock()
	k := devices.parked
	devices.parked = nil
	devices.Unlock()
	if k != nil {
		k.free()
	}
}

// A renderer made for a window again, as after a failure of its frames,
// makes its swap chain with the device that stayed, and draws.
func TestDevicePoolSameWindowAgain(t *testing.T) {
	emptyPool(t)
	s := gputest.BorderedCardScene(false)
	hwnd := hiddenWindow(t, s.Width, s.Height)
	for i := range 3 {
		r, err := New(hwnd)
		if err != nil {
			t.Skip("no Direct3D 11:", err)
		}
		if err := r.draw(s); err != nil {
			t.Fatalf("round %d: %v", i, err)
		}
		pix, stride := r.readBack(t)
		gputest.CompareStraightEdges(t, "d3d11-same-window-again", pix, stride, s)
		r.Release()
	}
}

// resetPrewarm forgets a prewarm, as a process that had none, and restores the
// seams it changes.
func resetPrewarm(t *testing.T) {
	t.Helper()
	soft, dev := softwareDefault, newDevice
	forget := func() {
		waitPrewarm()
		prewarm.Lock()
		prewarm.done = nil
		prewarm.Unlock()
	}
	t.Cleanup(func() {
		forget()
		softwareDefault, newDevice = soft, dev
	})
	forget()
}

// On a software adapter, or with the debug layer, nothing is made by the
// prewarm: the first renderer makes its device, as before.
func TestPrewarmMakesNothingOnASoftwareAdapterOrDebug(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T)
	}{
		{"software adapter", func(t *testing.T) { softwareDefault = func() bool { return true } }},
		{"debug layer", func(t *testing.T) { softwareDefault = func() bool { return false }; t.Setenv("MYGO_D3D_DEBUG", "1") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			emptyPool(t)
			resetPrewarm(t)
			tc.setup(t)
			made0 := devicesMade.Load()
			Prewarm()
			waitPrewarm()
			devices.Lock()
			has := devices.parked != nil
			devices.Unlock()
			if has {
				t.Error("the prewarm left a device in the pool")
			}
			if n := devicesMade.Load() - made0; n != 0 {
				t.Errorf("%d devices made by a prewarm that has to make none", n)
			}
		})
	}
}

// With a hardware adapter the device and shaders are made once, by the
// prewarm, and a renderer made while it is still at it waits for it and takes
// them: without the wait it would make a second device.
func TestPrewarmMakesTheFirstRenderersDevice(t *testing.T) {
	emptyPool(t)
	resetPrewarm(t)
	softwareDefault = func() bool { return false }
	// The prewarm's device is the first one asked for, and is held back until the
	// renderer has begun.
	var calls atomic.Int32
	entered, release := make(chan struct{}, 1), make(chan struct{})
	made := newDevice
	newDevice = func() (*device.Lease, error) {
		if calls.Add(1) == 1 {
			entered <- struct{}{}
			<-release
		}
		return made()
	}
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	made0, shaders := devicesMade.Load(), shadersMade.Load()
	Prewarm()
	Prewarm() // a second call starts nothing
	wait.For(t, "the prewarm to ask for its device", entered)
	hwnd := hiddenWindow(t, 64, 64)
	type made2 struct {
		r   *Renderer
		err error
	}
	got := make(chan made2, 1)
	go func() {
		r, err := New(hwnd)
		got <- made2{r, err}
	}()
	once.Do(func() { close(release) })
	g := wait.For(t, "the first renderer", got)
	if g.err != nil {
		t.Skip("no Direct3D 11:", g.err)
	}
	defer g.r.Release()
	if n := devicesMade.Load() - made0; n != 1 {
		t.Errorf("%d devices made for the prewarm and the first renderer, want 1: the renderer made its own", n)
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("the device was asked for %d times, want 1", n)
	}
	if n := shadersMade.Load() - shaders; n != 1 {
		t.Errorf("%d sets of shaders made, want 1", n)
	}
}

// The pool's default adapter is the one device.New makes a device of the GPU
// on: the primary display's, or Windows' choice where the user chose a GPU
// for the binary. Otherwise every pooled device would be freed and made
// again, the prewarm's too.
func TestDefaultAdapterIsNewDevices(t *testing.T) {
	check := func(t *testing.T) {
		d, err := ownDevice()
		if err != nil {
			t.Skip("no Direct3D 11:", err)
		}
		defer releaseDevice(d)
		if d.warp {
			t.Skip("WARP device: no GPU")
		}
		if luid, ok := defaultAdapterLUID(); !ok || luid != d.luid {
			t.Errorf("default adapter %#x (%v), device.New's %#x", luid, ok, d.luid)
		}
		if desc, ok := defaultAdapterDesc1(); !ok || desc.LUID != d.luid {
			t.Errorf("default adapter's DESC1 %#x (%v), device.New's %#x", desc.LUID, ok, d.luid)
		}
	}
	t.Run("Windows chooses", check)
	t.Run("the user chose a GPU", func(t *testing.T) {
		exe, err := os.Executable()
		if err != nil {
			t.Skip(err)
		}
		path := syscall.StringToUTF16Ptr(`Software\Microsoft\DirectX\UserGpuPreferences`)
		var key syscall.Handle
		var disposition uint32
		if r, _, _ := procRegCreateKeyEx.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(path)), 0, 0, 0, syscall.KEY_SET_VALUE|syscall.KEY_QUERY_VALUE, 0, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&disposition))); r != 0 {
			t.Skipf("RegCreateKeyEx: %d", r)
		}
		defer syscall.RegCloseKey(key)
		if disposition == 1 { // REG_CREATED_NEW_KEY
			defer procRegDeleteKey.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(path)))
		}
		name := syscall.StringToUTF16Ptr(exe)
		var n uint32
		if syscall.RegQueryValueEx(key, name, nil, nil, nil, &n) == nil {
			t.Skip("the user chose a GPU for this binary")
		}
		value, _ := syscall.UTF16FromString("GpuPreference=1;")
		if r, _, _ := procRegSetValueEx.Call(uintptr(key), uintptr(unsafe.Pointer(name)), 0, syscall.REG_SZ, uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)*2)); r != 0 {
			t.Fatalf("RegSetValueEx: %d", r)
		}
		defer procRegDeleteValue.Call(uintptr(key), uintptr(unsafe.Pointer(name)))
		if device.DisplayAdapter() != 0 {
			t.Fatal("device.New takes the display's adapter where the user chose a GPU")
		}
		check(t)
	})
}

var (
	advapi32           = syscall.NewLazyDLL(device.SystemDir() + `\advapi32.dll`)
	procRegCreateKeyEx = advapi32.NewProc("RegCreateKeyExW")
	procRegSetValueEx  = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValue = advapi32.NewProc("RegDeleteValueW")
	procRegDeleteKey   = advapi32.NewProc("RegDeleteKeyW")
)

// The description of the default adapter is the adapter device.New takes: the
// LUID of DESC1 (read through its layout) is the one defaultLUID reads.
func TestDefaultAdapterDescription(t *testing.T) {
	d, ok := defaultAdapterDesc1()
	if !ok {
		t.Skip("no DXGI adapter")
	}
	if luid, ok := defaultAdapterLUID(); ok && luid != d.LUID {
		t.Errorf("DESC1 has LUID %#x, DESC has %#x: a wrong layout or slot", d.LUID, luid)
	}
	t.Logf("the default adapter is software: %v (flags %#x, vendor %#x)", defaultAdapterIsSoftware(), d.Flags, d.VendorID)
}
