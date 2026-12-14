//go:build widget_unported

package widget

import "testing"

func TestRuleInRangeUnported(t *testing.T) {
	ep := ErrorProvider()
	n := Rule(ep, NumericUpDown(0, 100, 1), InRange(1, 10, "1 to 10"))
	NewTester(t, n, 400, 100)
	for _, c := range []struct {
		v  float64
		ok bool
	}{{0, false}, {5, true}} {
		n.SetValue(c.v)
		ok := ep.Validate()
		msg := ep.Error(n)
		if ok != c.ok || (msg == "1 to 10") == c.ok {
			t.Errorf("value %v: Validate %v, Error %q; want ok %v", c.v, ok, msg, c.ok)
		}
	}
}
