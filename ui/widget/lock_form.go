package widget

import "github.com/egoist/mygo"

// shown are the windows on screen, with the Form each shows. Guarded by mu.
var shown = map[*mygo.Window]*Form{}
