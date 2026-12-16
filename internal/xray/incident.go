package xray

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

var incident struct {
	sync.Mutex
	Text string
}

func LastIncident() string { incident.Lock(); defer incident.Unlock(); return incident.Text }
func noteExit(pid int, reason string) {
	when := time.Now()
	store := func(msg string) {
		incident.Lock()
		defer incident.Unlock()
		incident.Text = when.In(time.FixedZone("IR", 12600)).Format("2006/01/02 15:04:05") + " · " + msg
	}
	store("توقف غیرمنتظره · " + reason)
	if runtime.GOOS == "linux" && strings.Contains(reason, "killed") {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			b, _ := exec.CommandContext(ctx, "journalctl", "-k", "--since", fmt.Sprintf("@%d", when.Unix()-60), "--no-pager", "-n", "300").Output()
			if strings.Contains(strings.ToLower(string(b)), fmt.Sprintf("killed process %d (xray", pid)) {
				store("کمبود حافظه (OOM) · پایان پردازش توسط سیستم‌عامل")
			}
		}()
	}
}
