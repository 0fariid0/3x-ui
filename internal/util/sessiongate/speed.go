package sessiongate

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// Stream metadata stays on the stream. Only an open report leases a byte window.
type target struct{ email, addr string }

func StreamOf(ctx context.Context) *Stream { s, _ := ctx.Value(streamKey{}).(*Stream); return s }
func BindTarget(ctx context.Context, email, addr string) {
	if s := StreamOf(ctx); s != nil && email != "" && len(addr) <= 300 {
		s.target.Store(&target{email, addr})
	}
}

type rateWindow struct {
	until, start time.Time
	totals       map[string][2]int64
	limited      bool
	last         map[string]any
}

var rates = map[string]*rateWindow{}
var rateLock sync.Mutex
var watching atomic.Bool

func (s *Stream) AddTarget(up bool, n int64) {
	if s == nil || n <= 0 || !watching.Load() {
		return
	}
	t := s.target.Load()
	if t == nil {
		return
	}
	rateLock.Lock()
	defer rateLock.Unlock()
	w := rates[t.email]
	if w == nil || !time.Now().Before(w.until) {
		return
	}
	b, ok := w.totals[t.addr]
	if !ok && len(w.totals) >= 512 {
		w.limited = true
		return
	}
	if up {
		b[0] += n
	} else {
		b[1] += n
	}
	w.totals[t.addr] = b
}
func expireRates() {
	rateLock.Lock()
	defer rateLock.Unlock()
	now := time.Now()
	for k, w := range rates {
		if !w.until.After(now) {
			delete(rates, k)
		}
	}
	if len(rates) > 0 {
		time.AfterFunc(5*time.Second, expireRates)
	} else {
		watching.Store(false)
	}
}
func TargetRates(email string) map[string]any {
	rateLock.Lock()
	defer rateLock.Unlock()
	now := time.Now()
	w := rates[email]
	if w == nil || !w.until.After(now) {
		if email == "" || w == nil && len(rates) >= 32 {
			return nil
		}
		if !watching.Swap(true) {
			time.AfterFunc(5*time.Second, expireRates)
		}
		w = &rateWindow{start: now, totals: map[string][2]int64{}, last: map[string]any{"ready": false}}
		rates[email] = w
	}
	w.until = now.Add(10 * time.Second)
	if d := now.Sub(w.start).Seconds(); d >= 2 {
		rows := map[string]any{}
		for k, b := range w.totals {
			rows[k] = []any{float64(b[0]) / d, float64(b[1]) / d}
		}
		w.last = map[string]any{"ready": true, "rows": rows, "limited": w.limited}
		w.start = now
		w.totals = map[string][2]int64{}
		w.limited = false
	}
	return w.last
}
