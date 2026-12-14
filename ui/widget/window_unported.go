//go:build widget_unported

package widget

// What of Form waits for the families it serves. Each goes back to window.go,
// or to a hook it calls, as its family is ported.
//
// The fields of Form:
//
//	qatRibbon *RibbonWidget     // the ribbon whose Quick Access Toolbar the header bar draws (ribbon_qat.go)
//	menuBar   *MenuBarWidget    // the first menu bar the view drew, which F10 takes the keyboard to
//	modeBar   *MenuBarWidget    // the menu bar in its keyboard mode, nil for none
//	toasts    []toastOp         // ShowToast and CloseToast since the last frame, for it to hand to ui
//	wait      *waitText         // ShowWait's, nil when not waiting
//	titleTabs *TabControlWidget // SetTitleTabs's: the header bar draws its tabs (tabform.go)
//
// The hooks the view called: in the header bar, headerTabs in place of its
// items and title while titleTabs is set, and headerQAT after the items at its
// start; after the rows, formQATEnd (the toolbar of a ribbon gone), toastHook
// (before the form's keys: Escape in a toast closes it), then waitHook (above
// the toasts).
//
// In measureFit, the height of a dialog with sidebars is that of its tallest
// page, measured before the limit of the work area:
//
//		measure := func() int {
//			return int(math.Ceil(float64(ui.View(w.view).MeasureHeight(float32(width), float32(disp.ScaleFactor)))))
//		}
//		h = measure()
//		// A sidebar's dialog fits its tallest page, not the one shown first: the
//		// others are measured, built headless once, each in its turn.
//		mu.Lock()
//		sidebars := w.sidebars()
//		mu.Unlock()
//		for _, sb := range sidebars {
//			mu.Lock()
//			pages := sb.pagesToMeasure()
//			mu.Unlock()
//			for _, name := range pages {
//				mu.Lock()
//				sb.measureAs = name
//				mu.Unlock()
//				h = max(h, measure())
//			}
//			mu.Lock()
//			sb.measureAs = ""
//			mu.Unlock()
//		}
//
// and, at its end, under mu:
//
//		// A sidebar that is the whole content scrolls its pages inside it, and the
//		// sidebar's list stays in view: the dialog does not scroll as a whole,
//		// unless a page is a viewport and so does not scroll itself.
//		if sb := soleSidebar(w.root); sb != nil && scroll {
//			scroll = false
//			for _, p := range sb.pages {
//				scroll = scroll || isViewport(p)
//			}
//		}

// sidebars returns the sidebars of the form's controls, hidden ones too.
// Under mu.
func (w *Form) sidebars() []*SidebarWidget {
	var out []*SidebarWidget
	seen := map[*core]bool{}
	var walk func(Control)
	walk = func(c Control) {
		if c == nil || seen[c.base()] {
			return
		}
		seen[c.base()] = true
		if sb, ok := c.(*SidebarWidget); ok {
			out = append(out, sb)
		}
		if h, ok := c.(interface{ children() []Control }); ok {
			for _, k := range h.children() {
				walk(k)
			}
		}
	}
	walk(w.root) // the header, tool strip and status strip hold no sidebars
	return out
}

// soleSidebar returns the sidebar that is the content of root: root itself, or
// the one thing but labels in a box (a dialog's title, subtitle and content).
// Under mu.
func soleSidebar(root Control) *SidebarWidget {
	switch r := root.(type) {
	case *SidebarWidget:
		return r
	case *BoxWidget:
		var found *SidebarWidget
		for _, it := range r.items {
			switch w := it.w.(type) {
			case *LabelWidget:
			case *SidebarWidget:
				if found != nil {
					return nil
				}
				found = w
			default:
				return nil
			}
		}
		return found
	}
	return nil
}
