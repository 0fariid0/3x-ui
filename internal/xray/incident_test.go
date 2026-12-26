package xray

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIncidentHistory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "core_incidents.json")
	report := []byte("panic: extending out of bound\nsecret-token\n\t/go/src/buffer.go:121 +0x42")
	if e := os.WriteFile(filepath.Join(dir, "core_crash_20261226_115115_000000000.log"), report, 0600); e != nil {
		t.Fatal(e)
	}
	h := &incidentHistory{}
	h.load(path)
	if len(h.rows) != 1 || h.rows[0].Frames != "buffer.go:121" || !strings.Contains(h.rows[0].Reason, "بافر") {
		t.Fatal(h.rows)
	}
	for i := 1; i <= 12; i++ {
		h.save(path, Incident{At: int64(i), PID: i}, false)
	}
	h.save(path, Incident{At: 1, PID: 1, Reason: "old"}, true)
	h.save(path, Incident{At: 7, PID: 7, Reason: "OOM"}, true)
	other := &incidentHistory{}
	other.load(path)
	if len(other.rows) != 10 || other.rows[0].PID != 12 || other.rows[9].PID != 3 || other.rows[5].Reason != "OOM" {
		t.Fatal(other.rows)
	}
	data, _ := json.Marshal(diagnose(1, "26.12.22", "exit status 2", "secret-token", report))
	if strings.Contains(string(data), "secret-token") {
		t.Fatal("sensitive content")
	}
	if strings.Contains(diagnose(2, "", "signal: killed", "", nil).Reason, "OOM") {
		t.Fatal("unconfirmed OOM")
	}
}
func TestLegacyXDNSVersion(t *testing.T) {
	b := []byte(`{"inbounds":[{"streamSettings":{"finalmask":{"udp":[{"type":"xdns","settings":{"domains":["example.com:txt"]}}]}}}]}`)
	if string(AdaptXDNS(b, "26.11.9")) != string(b) || !strings.Contains(string(AdaptXDNS(b, "26.12.22")), "names") {
		t.Fatal("version mismatch")
	}
}
