package ui

// MenuItemDestructive reports whether the context menu shown has an item
// labeled label that is destructive (MenuItem.Danger).
func (t *Tester) MenuItemDestructive(label string) bool {
	if t.h.menu == nil {
		return false
	}
	for _, it := range t.h.menu.Items {
		if it.Label == label && it.Destructive {
			return true
		}
	}
	return false
}
