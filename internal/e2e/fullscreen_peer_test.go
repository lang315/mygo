//go:build !js

package e2e

import (
	"bufio"
	"fmt"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// fullScreenPeer is another app with a window in full screen, on its own
// Space. It prints "full screen" once the window goes full screen (the
// test waits for its Space to show), and quits when its stdin is closed or
// written to.
func fullScreenPeer() {
	mygo.App.SetName("MyGoFullScreenPeer")
	mygo.App.WhenReady(func() {
		go func() {
			w := mygo.NewWindow(mygo.WindowOptions{Title: "Full screen", Width: 400, Height: 300,
				Content: ui.View(func(c *ui.Context) { ui.Text(c, "full screen") })})
			w.Focus()
			w.SetFullScreen(true)
			if wait.Poll(w.IsFullScreen) {
				fmt.Println("full screen")
			} else {
				fmt.Println("no full screen")
			}
			_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
