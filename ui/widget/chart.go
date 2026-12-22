package widget

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// ChartKind says how a Chart draws its data.
type ChartKind uint8

const (
	// LineChart draws each series as a line through its values.
	LineChart ChartKind = iota
	// BarChart draws each value as a bar, the series side by side.
	BarChart
	// PieChart divides a donut among the first series' values.
	PieChart
)

// ChartSeries is a named list of values, one for each label of the chart.
type ChartSeries struct {
	Name   string
	Values []float64
}

// ChartWidget draws a line, bar or pie chart of its data, over package
// ui/chart. Set the data with SetLabels and SetSeries from any goroutine;
// the chart draws the new data at the next frame. NaN and infinite values
// are not drawn: a line breaks there and a bar is missing. It has no look
// settings: use ui/chart in a Custom control for a chart of your own.
//
// Line and bar charts are one control that takes the pointer and the
// keyboard: the point nearest the pointer, or the one the arrows, Home and
// End come to, is named for assistive technology and in the tooltip-like
// value of the plot; a click selects it. The cost of a frame does not grow
// with the number of points that are not drawn.
type ChartWidget struct {
	common[ChartWidget]
	kind     ChartKind
	title    string
	labels   []string
	series   []ChartSeries
	selected int
	onSelect func()
	// made counts the changes of the data, the title and the kind: the
	// chart is made anew at each.
	made int

	// The drawing's scratch, touched only by paints, outside mu: it relies on
	// every paint of a chart being on the main thread (lock.go), as real
	// windows paint.
	bx, by    []float32
	points    [][2]float32
	ysScratch []float32
}

// Chart makes an empty chart of a kind.
func Chart(kind ChartKind) *ChartWidget {
	c := &ChartWidget{kind: kind, selected: -1}
	c.init(c)
	return c
}

// SetTitle names the chart for assistive technology.
func (c *ChartWidget) SetTitle(s string) *ChartWidget {
	c.change(func() { c.title = s; c.made++ })
	return c
}

// SetLabels sets the category of each value: the x axis of a line or bar
// chart, the slices of a pie. The slices are copied.
func (c *ChartWidget) SetLabels(labels ...string) *ChartWidget {
	c.change(func() {
		c.labels = append([]string(nil), labels...)
		c.made++
		c.clampSelection()
	})
	return c
}

// SetSeries sets the data: one series for a pie, any number for a line or
// bar chart, whose legend names them. A value beyond the labels is not
// drawn, a missing one is not either, and NaN or infinite values are left
// out: a line breaks there and a bar is missing. A selection beyond the new
// data is cleared, without running OnSelect.
func (c *ChartWidget) SetSeries(series ...ChartSeries) *ChartWidget {
	c.change(func() {
		c.series = make([]ChartSeries, len(series))
		for i, s := range series {
			c.series[i] = ChartSeries{s.Name, append([]float64(nil), s.Values...)}
		}
		c.made++
		c.clampSelection()
	})
	return c
}

// clampSelection clears a selection beyond the data. Under mu.
func (c *ChartWidget) clampSelection() {
	n := 0
	for _, s := range c.series {
		n = max(n, len(s.Values))
	}
	if c.selected >= min(n, len(c.labels)) {
		c.selected = -1
	}
}

// Selected returns the index of the label the user clicked, -1 for none.
func (c *ChartWidget) Selected() int { mu.Lock(); defer mu.Unlock(); return c.selected }

// OnSelect runs fn, on the event goroutine, after the user clicked a bar,
// point or slice. A setter does not run it.
func (c *ChartWidget) OnSelect(fn func()) *ChartWidget {
	c.change(func() { c.onSelect = fn })
	return c
}

// plainChartColors are the series' and slices' colors, in order, without a
// skin; a skin gives its Chart.
var plainChartColors = []style.Color{
	style.Hex("#2563eb"), style.Hex("#16a34a"), style.Hex("#ea580c"), style.Hex("#9333ea"),
	style.Hex("#0891b2"), style.Hex("#db2777"), style.Hex("#ca8a04"), style.Hex("#4b5563"),
}

func chartColor(colors []style.Color, i int) style.Color { return colors[i%len(colors)] }

// chartColors are the series' colors under the theme t: the skin's, else
// plainChartColors.
func chartColors(t *ui.Theme) []style.Color {
	if tk := skinhook.Get(t.Dark); tk != nil {
		return tk.Chart[:]
	}
	return plainChartColors
}

func fmtValue(v float64) string { return fmt.Sprintf("%.4g", v) }

// finite reports whether v is drawn.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// legendMax is how many entries a legend shows.
const legendMax = 12

// remake makes the chart anew as its data, its title or its kind change.
func (c *ChartWidget) remake(_ *ui.Context, place func()) {
	ui.DynamicOn(read(&c.core, func() int { return c.made }), func(int) { place() })
}

func (c *ChartWidget) build(ctx *ui.Context) ui.Element {
	// The drawing and the selection read these copies: the setters replace
	// the slices, never change them, and make the chart anew.
	mu.Lock()
	kind, title, labels, series := c.kind, c.title, c.labels, c.series
	mu.Unlock()
	if title == "" {
		title = "Chart"
	}
	colors := func() []style.Color { skinOf(ctx); return chartColors(ctx.Theme()) }
	selected := read(&c.core, func() int { return c.selected })
	pick := func(i int) {
		mu.Lock()
		c.selected = i
		c.changed()
		mu.Unlock()
		c.postHandler(&c.onSelect)
	}
	// The chart draws in its box alone, whatever height it is given.
	root := ui.Column().Style(style.Gap(func() float32 { return ctx.Theme().Space(2) }), style.Overflow(style.Clip),
		style.Dynamic(read(&c.core, func() style.Attr {
			if c.style.set&pWidth == 0 {
				// The plot has no width of its own: 160 DIPs keep it readable
				// in a row, unless the app gives the chart a width.
				return style.MinWidth(160)
			}
			return style.Attr{}
		})))
	return root.Children(func() {
		if kind == PieChart {
			c.buildPie(ctx, title, labels, series, selected, pick)
		} else {
			c.buildPlot(ctx, kind, title, labels, series, selected, pick)
		}
		buildLegend(ctx, kind, labels, series, colors)
	})
}

func buildLegend(ctx *ui.Context, kind ChartKind, labels []string, series []ChartSeries, colors func() []style.Color) {
	items := len(series)
	if kind == PieChart {
		items = len(labels)
	} else if items < 2 {
		return
	}
	more := max(items-legendMax, 0)
	items = min(items, legendMax)
	small := style.FontSize(func() float32 { return ctx.Theme().FontSize - 1 })
	ui.Row().Style(style.Gap(func() float32 { return ctx.Theme().Space(3) }), style.Wrap(true)).Children(func() {
		for i := 0; i < items; i++ {
			name := ""
			if kind == PieChart {
				name = labels[i]
			} else {
				name = series[i].Name
			}
			ui.Row().Style(style.Gap(func() float32 { return ctx.Theme().Space(1) }), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(10), style.Height(10), style.Radius(2), style.NoShrink(true),
					style.Background(func() style.Color { return chartColor(colors(), i) }))
				ui.Text(name).Style(style.NoWrap(true), small)
			})
		}
		if more > 0 {
			ui.Text(fmt.Sprintf("+%d more", more)).Style(style.NoWrap(true), small, style.TextColor(style.Palette.TextMuted))
		}
	})
}

// extent returns the lowest and highest value drawn, with 0 inside.
func extent(labels []string, series []ChartSeries) (lo, hi float64) {
	for _, s := range series {
		for i, v := range s.Values {
			if i >= len(labels) || !finite(v) {
				continue
			}
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
	}
	if hi == lo {
		hi = lo + 1
	}
	return lo, hi
}

// axisTicks returns about eight of the x axis's ticks, so that a long axis
// costs the same as a short one.
func axisTicks(x chart.Band, labels []string) []chart.Tick {
	if len(labels) <= 8 {
		return x.Ticks()
	}
	step := (len(labels) + 7) / 8
	var out []chart.Tick
	for i := 0; i < len(labels); i += step {
		out = append(out, chart.Tick{At: x.At(i), Value: float64(i), Label: labels[i]})
	}
	return out
}

func (c *ChartWidget) buildPlot(ctx *ui.Context, kind ChartKind, name string, labels []string, series []ChartSeries, selected func() int, pick func(int)) {
	lo, hi := extent(labels, series)
	y := chart.NewLinear(lo, hi).Nice(4)
	x := chart.NewBand(labels...).Padding(0.25, 0.1)
	if kind == LineChart {
		x = chart.NewBand(labels...)
	}
	xs := make([]float32, len(labels))
	for i := range xs {
		xs[i] = x.At(i)
	}
	ticks := y.Ticks(4)
	top := -1 // the tick highest on the plot, whose label's line sizes the inset above it
	for i, tk := range ticks {
		if top < 0 || tk.At > ticks[top].At {
			top = i
		}
	}
	var topLabel ui.Element
	label := func(side chart.Side, tk chart.Tick) {
		e := ui.Text(tk.Label).Style(style.NoWrap(true), style.FontSize(func() float32 { return ctx.Theme().FontSize - 2 }),
			style.TextColor(style.Palette.TextMuted))
		if side == chart.Left && top >= 0 && tk == ticks[top] {
			topLabel = e
		}
	}
	describe := func(i int) string {
		var parts []string
		for _, s := range series {
			if i < len(s.Values) && finite(s.Values[i]) {
				n := fmt.Sprintf("%s: %s", labels[i], fmtValue(s.Values[i]))
				if s.Name != "" {
					n = s.Name + ", " + n
				}
				parts = append(parts, n)
			}
		}
		if len(parts) == 0 {
			return labels[i]
		}
		var out strings.Builder
		out.WriteString(parts[0])
		for _, s := range parts[1:] {
			out.WriteString("; " + s)
		}
		return out.String()
	}
	hover := ui.NewSignal(-1) // the point under the pointer or the keys
	t := ctx.Theme()
	// The plot fills the height the legend leaves, 220 in a chart of no size,
	// 60 at least; the top inset holds the half of the top tick's label that
	// is above the plot.
	plot := chart.Plot(chart.Axes{Left: ticks, Bottom: axisTicks(x, labels), Label: label, Gap: 6}, func(area ui.Element) {
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			colors := chartColors(t)
			for _, tk := range ticks {
				p.Line(r.X, chart.Y(r, tk.At), r.X+r.W, chart.Y(r, tk.At), 1, t.Resolve(t.Border))
			}
			if kind == LineChart {
				c.drawLines(p, r, y, xs, labels, series, colors)
			} else {
				drawBars(p, r, x, y, labels, series, colors)
			}
			mu.Lock()
			s := c.selected
			mu.Unlock()
			if s >= 0 && s < len(xs) {
				fx := chart.X(r, xs[s])
				p.Line(fx, r.Y, fx, r.Y+r.H, 1, t.Resolve(t.TextMuted))
			}
		})
		chart.Select(area, chart.Selection{Index: hover, Xs: func() []float32 { return xs }, Describe: describe})
		// Named by the title, the point chosen its value, as the fork's
		// chart.Select did.
		area.Label(name).FocusRingOffset(ringInside(t)).Value(func() string {
			if i := hover.Get(); i >= 0 && i < len(xs) {
				return describe(i)
			}
			return ""
		})
		area.OnClick(func() {
			if i := hover.Peek(); i >= 0 {
				pick(i)
			}
		})
		ui.Watch(selected, func(int, int) { area.Repaint() })
	})
	plot.Style(style.Basis(220), style.Grow(1), style.MinHeight(60), style.PaddingTop(func() float32 {
		ctx.Theme()
		if topLabel == (ui.Element{}) {
			return 0
		}
		_, h := topLabel.MeasureWithin(1e30, 1e30)
		return h / 2
	}))
}

// drawLines paints the lines. It runs outside mu, on the drawing thread, and
// touches only its arguments and the scratch below.
func (c *ChartWidget) drawLines(p *ui.Painter, r ui.Rect, y chart.Linear, xsAll []float32, labels []string, series []ChartSeries, colors []style.Color) {
	px := int(math.Ceil(float64(r.W * p.Scale())))
	for si, s := range series {
		n := min(len(s.Values), len(labels))
		xs, ys := c.ensureScratch(n)
		for i := range n {
			xs[i] = xsAll[i]
			if finite(s.Values[i]) {
				ys[i] = y.At(s.Values[i])
			} else {
				ys[i] = float32(math.NaN())
			}
		}
		c.bx, c.by = chart.MinMax(c.bx, c.by, xs, ys, px)
		c.points = c.points[:0]
		for i, fx := range c.bx {
			c.points = append(c.points, [2]float32{chart.X(r, fx), chart.Y(r, c.by[i])})
		}
		p.StrokePolyline(c.points, 2, chartColor(colors, si))
	}
}

// ensureScratch returns two slices of n floats, reused from frame to frame.
func (c *ChartWidget) ensureScratch(n int) (xs, ys []float32) {
	if cap(c.ysScratch) < 2*n {
		c.ysScratch = make([]float32, 2*n)
	}
	return c.ysScratch[:n], c.ysScratch[n : 2*n]
}

func drawBars(p *ui.Painter, r ui.Rect, x chart.Band, y chart.Linear, labels []string, series []ChartSeries, colors []style.Color) {
	n := max(len(series), 1)
	for si, s := range series {
		for i, v := range s.Values {
			if i >= len(labels) || !finite(v) {
				continue
			}
			b := x.Band(i)
			w := (b.Hi - b.Lo) / float32(n)
			sp := y.Span(0, v)
			x0, x1 := chart.X(r, b.Lo+w*float32(si)), chart.X(r, b.Lo+w*float32(si+1))
			y0, y1 := chart.Y(r, sp.Hi), chart.Y(r, sp.Lo)
			p.Fill(ui.Rect{X: x0, Y: min(y0, y1), W: x1 - x0, H: abs32(y1 - y0)}, chartColor(colors, si), 2)
		}
	}
}

// ringInside is the focus ring offset that keeps a plot's ring inside it,
// where the chart's clip leaves it whole.
func ringInside(t *ui.Theme) float32 {
	if t.FocusRingWidth > 0 {
		return -t.FocusRingWidth
	}
	return -2 // the theme's default width
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func (c *ChartWidget) buildPie(ctx *ui.Context, name string, labels []string, series []ChartSeries, selected func() int, pick func(int)) {
	var values []float64
	if len(series) > 0 {
		for i, v := range series[0].Values {
			if i < len(labels) {
				if !finite(v) {
					v = 0
				}
				values = append(values, v)
			}
		}
	}
	total := 0.0
	for _, v := range values {
		total += math.Max(v, 0)
	}
	slices := chart.Pie(values, 0.02)
	describe := func(i int) string {
		share := 0.0
		if total > 0 {
			share = math.Max(values[i], 0) / total * 100
		}
		if share > 0 && share < 1 {
			return fmt.Sprintf("%s: %s (%.1f%%)", labels[i], fmtValue(values[i]), share)
		}
		return fmt.Sprintf("%s: %s (%.0f%%)", labels[i], fmtValue(values[i]), share)
	}
	n := len(slices)
	hover := ui.NewSignal(-1) // the slice the keys or the pointer are on
	t := ctx.Theme()
	chart.Plot(chart.Axes{}, func(area ui.Element) {
		area.Label(name).FocusRingOffset(ringInside(t)).Focusable()
		// As chart.Select does for lines and bars: the arrows, Home and End
		// move it, Escape clears it, Enter and Space select it.
		move := func(i int) {
			i = max(0, min(n-1, i))
			hover.Set(i)
			ctx.Announce(describe(i))
		}
		area.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || n == 0 {
				return false
			}
			i := hover.Peek()
			switch k.Key {
			case ui.KeyRight, ui.KeyDown:
				move(i + 1)
			case ui.KeyLeft, ui.KeyUp:
				if i < 0 {
					move(n - 1)
				} else {
					move(i - 1)
				}
			case ui.KeyHome:
				move(0)
			case ui.KeyEnd:
				move(n - 1)
			case ui.KeyEscape:
				if i < 0 {
					return false
				}
				hover.Set(-1)
			case ui.KeyEnter, ui.KeySpace:
				if i < 0 {
					return false
				}
				pick(i)
			default:
				return false
			}
			return true
		})
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			colors := chartColors(p.Theme())
			mu.Lock()
			sel := c.selected
			mu.Unlock()
			on := hover.Peek()
			size := min(r.W, r.H)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for i, s := range slices {
				outer := size / 2
				if i == sel || i == on {
					outer -= 4
				}
				p.FillPath(chart.Sector(cx, cy, size/2*0.55, outer, s), chartColor(colors, i))
			}
		})
		// The slice under the pointer, named as the value of the plot. The
		// pointer chooses while it is over a slice and lets go of the choice
		// off the slices and as it leaves, as chart.Select does for lines
		// and bars.
		area.OnPointerMove(func(px, py float32) {
			if n == 0 {
				return
			}
			b := area.Bounds()
			size := min(b.W, b.H)
			if i, ok := chart.SliceAt(slices, px-b.W/2, py-b.H/2, size/2*0.55, size/2); ok && total > 0 {
				hover.Set(i)
			} else {
				hover.Set(-1)
			}
		})
		area.OnHover(func(in bool) {
			if !in {
				hover.Set(-1)
			}
		})
		area.OnClick(func() {
			if i := hover.Peek(); i >= 0 {
				pick(i)
			}
		})
		describeOn := func() string {
			if i := hover.Get(); i >= 0 && i < n {
				return describe(i)
			}
			return ""
		}
		area.Value(describeOn).Tooltip(describeOn)
		ui.Watch(func() [2]int { return [2]int{hover.Get(), selected()} }, func(_, _ [2]int) { area.Repaint() })
	}).Style(style.Height(200), style.MinHeight(60), style.Width(200), style.MaxWidth(style.Percent(100)))
}
