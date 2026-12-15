package widget

import "fmt"

// ViewMode is how a ListView shows its rows.
type ViewMode int

const (
	// ViewDetails shows the rows in columns that sort, as a DataGridView does.
	// It is the zero value: WinForms' default is large icons.
	ViewDetails ViewMode = iota
	// ViewLargeIcon shows each row as an icon over its text, in a grid.
	ViewLargeIcon
	// ViewSmallIcon shows each row as a small icon before its text, in a grid.
	ViewSmallIcon
	// ViewList shows each row as a small icon before its text, in one column.
	ViewList
)

func (m ViewMode) String() string {
	switch m {
	case ViewDetails:
		return "Details"
	case ViewLargeIcon:
		return "LargeIcon"
	case ViewSmallIcon:
		return "SmallIcon"
	case ViewList:
		return "List"
	}
	return fmt.Sprintf("ViewMode(%d)", int(m))
}
