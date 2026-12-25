package reactive

// probe is the node Reads runs its function as, made once: an effect of
// no owner, which nothing runs again.
var probe = node{kind: kindEffect, self: probeRun{}}

// probeRun is the probe's computer: a write fn makes to what it read
// queues the probe, which then does nothing.
type probeRun struct{}

func (probeRun) compute() bool { return true }

// Reads runs fn as an effect would, tracked, and reports whether it read a
// signal or a memo: an effect of fn that read none would never run again,
// and need not be made. What fn reads is not followed after it returns.
// A panic, as a read not ready, counts as a read (an effect would wait for
// it or fail), and is not passed on: the effect made then runs fn again
// and meets it. So does making something, which belongs to no owner here.
func Reads(fn func()) (reads bool) {
	if probe.flags&running != 0 {
		return true // fn reads through another Reads: as if it read
	}
	s := begin(&probe)
	defer func() {
		r := recover()
		made := probe.inner != nil
		if made {
			probe.inner.disposeOwned()
			probe.inner = nil
		}
		reads = r != nil || made || probe.depsTail != nil
		probe.depsTail = nil // everything it read is stale: end lets it go
		end(&probe, s, true)
	}()
	fn()
	return false
}
