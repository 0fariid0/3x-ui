package sessiongate

import (
	"testing"
	"time"
)

func TestLocalTraffic(t *testing.T) {
	if m, _ := TrackLocal("a", "8.8.8.8"); m != nil {
		t.Fatal("public")
	}
	m, a := TrackLocal("a", "10.30.3.1")
	_, b := TrackLocal("a", "::ffff:10.30.3.1")
	_, c := TrackLocal("b", "10.30.3.1")
	other, d := TrackLocal("a", "10.30.2.1")
	defer d()
	m.AddBytes(true, 100)
	m.AddBytes(false, 200)
	a()
	a()
	local.Lock()
	if len(m.users) != 2 || other.up.Load() != 0 {
		local.Unlock()
		t.Fatal("isolation")
	}
	m.sample(m.last.Add(5 * time.Second))
	s := m.points[0]
	local.Unlock()
	if s.up != 100 || s.down != 200 || s.seconds != 5 {
		t.Fatal(s)
	}
	b()
	c()
	local.Lock()
	defer local.Unlock()
	if len(m.users) != 0 {
		t.Fatal("stale users")
	}
}
