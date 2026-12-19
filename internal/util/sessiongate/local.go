package sessiongate

import (
	"sync"
	"sync/atomic"
	"time"
)

// LocalMeter keeps per-source counters separate from billable account stats.
type LocalMeter struct {
	up, down atomic.Int64
	users    map[string]int
	last     time.Time
	idle     int
	points   []sample
}
type sample struct {
	at       int64
	up, down int64
	seconds  float64
}

var local = struct {
	sync.Mutex
	once sync.Once
	rows map[string]*LocalMeter
}{rows: make(map[string]*LocalMeter)}

func TrackLocal(email, ip string) (*LocalMeter, func()) {
	k, err := key(email, ip)
	if err != nil || !k.IP.IsPrivate() {
		return nil, nil
	}
	local.Lock()
	defer local.Unlock()
	addr := k.IP.String()
	m := local.rows[addr]
	if m == nil {
		if len(local.rows) >= 512 {
			return nil, nil
		}
		m = &LocalMeter{users: make(map[string]int), last: time.Now()}
		local.rows[addr] = m
	}
	m.users[email]++
	m.idle = 0
	local.once.Do(func() {
		go func() {
			for now := range time.Tick(5 * time.Second) {
				local.Lock()
				for addr, r := range local.rows {
					r.sample(now)
					if r.idle >= 60 {
						delete(local.rows, addr)
					}
				}
				local.Unlock()
			}
		}()
	})
	return m, sync.OnceFunc(func() {
		local.Lock()
		defer local.Unlock()
		m.users[email]--
		if m.users[email] == 0 {
			delete(m.users, email)
		}
	})
}

func (m *LocalMeter) AddBytes(up bool, n int64) {
	if up {
		m.up.Add(n)
	} else {
		m.down.Add(n)
	}
}
func (m *LocalMeter) sample(now time.Time) {
	dt := now.Sub(m.last).Seconds()
	if dt <= 0 {
		return
	}
	m.last = now
	s := sample{now.Unix(), m.up.Swap(0), m.down.Swap(0), dt}
	if len(m.points) == 60 {
		copy(m.points, m.points[1:])
		m.points = m.points[:59]
	}
	m.points = append(m.points, s)
	if len(m.users) == 0 && s.up == 0 && s.down == 0 {
		m.idle++
	} else {
		m.idle = 0
	}
}
func LocalReport() map[string]any {
	local.Lock()
	defer local.Unlock()
	rows := make([]any, 0, len(local.rows))
	for ip, m := range local.rows {
		points := make([]any, 0, len(m.points))
		for _, s := range m.points {
			points = append(points, []any{s.at, s.up, s.down, s.seconds})
		}
		rows = append(rows, map[string]any{"ip": ip, "users": len(m.users), "points": points})
	}
	return map[string]any{"rows": rows, "limited": len(local.rows) >= 512}
}
