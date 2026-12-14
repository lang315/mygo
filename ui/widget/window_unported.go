//go:build widget_unported

package widget

// What of Form waits for the families it serves. Each goes back to window.go,
// or to a hook it calls, as its family is ported.
//
// The field of Form:
//
//	qatRibbon *RibbonWidget // the ribbon whose Quick Access Toolbar the header bar draws (ribbon_qat.go)
//
// The hooks the view called: in the header bar, headerQAT after the items at
// its start; after the rows, formQATEnd (the toolbar of a ribbon gone).
