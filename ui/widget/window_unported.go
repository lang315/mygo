//go:build widget_unported

package widget

// What of Form waits for the families it serves. Each goes back to window.go,
// or to a hook it calls, as its family is ported.
//
// The fields of Form:
//
//	qatRibbon *RibbonWidget     // the ribbon whose Quick Access Toolbar the header bar draws (ribbon_qat.go)
//	toasts    []toastOp         // ShowToast and CloseToast since the last frame, for it to hand to ui
//	wait      *waitText         // ShowWait's, nil when not waiting
//	titleTabs *TabControlWidget // SetTitleTabs's: the header bar draws its tabs (tabform.go)
//
// The hooks the view called: in the header bar, headerTabs in place of its
// items and title while titleTabs is set, and headerQAT after the items at its
// start; after the rows, formQATEnd (the toolbar of a ribbon gone), toastHook
// (before the form's keys: Escape in a toast closes it), then waitHook (above
// the toasts).
