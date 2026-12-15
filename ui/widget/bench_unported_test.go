//go:build widget_unported

package widget

// The kinds of BenchmarkWidgetFrame's neighbour
// TestWidgetFrameAllocatesNoClosuresPerWidget that are not ported.
func init() {
	widgetKinds = append(widgetKinds, []widgetKind{
		{"MaskedTextBox", 1, func(i int) Control { return MaskedTextBox("000-0000") }},
		{"TrackBar", 1, func(i int) Control { return TrackBar(0, 100) }},
	}...)
}
