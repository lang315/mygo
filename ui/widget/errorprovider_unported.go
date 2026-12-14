//go:build widget_unported

package widget

// What FocusFirst asks of the families that show one page at a time. Each
// method goes to the file of its family as that is ported: pager finds it.

func (n *TabControlWidget) showPage(i int) { n.SetPage(i) }

func (s *SidebarWidget) showPage(i int) { s.Select(s.names[i]) }
