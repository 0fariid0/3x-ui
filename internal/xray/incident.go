package xray

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/mhsanaei/3x-ui/v3/internal/config"
	"github.com/mhsanaei/3x-ui/v3/internal/logger"
)

type Incident struct {
	At                                            int64
	PID                                           int
	Version, Exit, Reason, Detail, Action, Frames string
}
type incidentHistory struct {
	sync.Mutex
	path string
	rows []Incident
}

var incidents incidentHistory

func (h *incidentHistory) load(path string) {
	if h.path == path {
		return
	}
	h.path = path
	h.rows = []Incident{}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// Import bounded reports from the old panel before writing the first new report.
		dir := filepath.Dir(path)
		entries, _ := os.ReadDir(dir)
		for i := len(entries) - 1; i >= 0 && len(h.rows) < 10; i-- {
			e := entries[i]
			n := e.Name()
			if !e.Type().IsRegular() || !strings.HasPrefix(n, crashReportPrefix) || !strings.HasSuffix(n, crashReportSuffix) {
				continue
			}
			stamp := strings.TrimSuffix(strings.TrimPrefix(n, crashReportPrefix), crashReportSuffix)
			if len(stamp) == 25 && stamp[15] == '_' {
				stamp = stamp[:15] + "." + stamp[16:]
			}
			when, err := time.ParseInLocation("20060102_150405.000000000", stamp, time.Local)
			if err != nil {
				continue
			}
			f, err := os.Open(filepath.Join(dir, n))
			if err != nil {
				continue
			}
			data, err := io.ReadAll(io.LimitReader(f, 65536))
			f.Close()
			if err != nil || !crashRegex.Match(data) {
				continue
			}
			x := diagnose(0, "", "", "", data)
			x.At = when.UnixMilli()
			h.rows = append(h.rows, x)
		}
	} else if err == nil {
		var rows []Incident
		if json.Unmarshal(b, &rows) == nil {
			h.rows = rows[:min(len(rows), 10)]
		}
	}
}
func incidentPath() string { return filepath.Join(config.GetLogFolder(), "core_incidents.json") }
func RecentIncidents() []Incident {
	incidents.Lock()
	defer incidents.Unlock()
	incidents.load(incidentPath())
	return append([]Incident{}, incidents.rows...)
}
func (h *incidentHistory) save(path string, x Incident, update bool) {
	h.Lock()
	defer h.Unlock()
	h.load(path)
	if update {
		found := false
		for i, r := range h.rows {
			if r.At == x.At && r.PID == x.PID {
				h.rows[i] = x
				found = true
				break
			}
		}
		if !found {
			return
		}
	} else {
		h.rows = append([]Incident{x}, h.rows[:min(9, len(h.rows))]...)
	}
	data, _ := json.Marshal(h.rows)
	if err := writeFileAtomic(path, data, 0600); err != nil {
		logger.Warning("Cannot persist core incidents: ", err)
	}
}

var framePattern = regexp.MustCompile(`(?m)^\s+(?:[^\n]*[/\\])?([a-zA-Z0-9_-]+\.go:[0-9]+)\b`)
var exitPattern = regexp.MustCompile(`^(exit status [0-9]+|signal: [a-zA-Z ()]+)$`)

// Never expose arbitrary log text, configuration, client identifiers or stack arguments.
func diagnose(pid int, version, exit, diagnostic string, report []byte) Incident {
	x := Incident{At: time.Now().UnixMilli(), PID: pid, Version: version, Reason: "توقف با علت نامشخص", Detail: "هسته متوقف شد. کد خروج به‌تنهایی علت را مشخص نمی‌کند.", Action: "گزارش سرویس x-ui را در همین زمان بررسی کنید."}
	if exitPattern.MatchString(exit) {
		x.Exit = exit
	}
	var frames []string
	for _, m := range framePattern.FindAllSubmatch(report, 4) {
		frames = append(frames, string(m[1]))
	}
	x.Frames = strings.Join(frames, " → ")
	s := strings.ToLower(diagnostic)
	panicText := strings.ToLower(string(report))
	switch {
	case strings.Contains(exit, "killed"):
		x.Reason = "توقف اجباری"
		x.Detail = "پردازش با سیگنال KILL بسته شد. کمبود حافظه هنوز تأیید نشده است."
		x.Action = "گزارش کرنل و محدودیت حافظهٔ سرویس را بررسی کنید."
	case strings.Contains(panicText, "extending out of bound"):
		x.Reason = "خطای محدودهٔ بافر"
		x.Detail = "هسته تلاش کرد بافر را فراتر از ظرفیت مجاز گسترش دهد و متوقف شد. این پیام به‌تنهایی پروتکل یا درخواست عامل را مشخص نمی‌کند."
		x.Action = "گزارش کرش را با نسخهٔ هسته نگه دارید و در صورت تکرار از نسخهٔ پایدار قبلی استفاده کنید."
	case strings.Contains(panicText, "gatereader") && strings.Contains(panicText, "pipe.reader"):
		x.Reason = "ناسازگاری خوانندهٔ اتصال"
		x.Detail = "هسته هنگام پردازش اتصال به جای pipe.Reader با gateReader روبه‌رو شد."
		x.Action = "سازگاری نسخهٔ هسته با تغییرات مدیریت اتصال و Mux را بررسی کنید."
	case len(report) > 0:
		x.Reason = "خطای داخلی هسته"
		x.Detail = "هسته خطای بحرانی ثبت کرده است. علت دقیق از گزارش کوتاه مشخص نیست."
		x.Action = "فایل core_crash مربوط به همین زمان را در پوشهٔ لاگ بررسی کنید."
	case strings.Contains(s, "address already in use"):
		x.Reason = "پورت اشغال است"
		x.Detail = "هسته نتوانست روی آدرس و پورت درخواستی گوش بدهد."
		x.Action = "پورت‌های تکراری اینباند و سرویس‌های دیگر را بررسی کنید."
	case strings.Contains(s, "permission denied"):
		x.Reason = "دسترسی رد شد"
		x.Detail = "سیستم‌عامل اجازهٔ انجام عملیات را نداد."
		x.Action = "مجوز خواندن فایل‌ها، گواهی و دسترسی پورت را بررسی کنید."
	case strings.Contains(s, "geosite") || strings.Contains(s, "geoip"):
		x.Reason = "خطای داده‌های مسیریابی"
		x.Detail = "پیام خطای هسته به GeoIP یا GeoSite اشاره دارد."
		x.Action = "فایل‌های dat و نام دسته‌ها در قوانین را بررسی کنید."
	case strings.Contains(s, "failed to load config") || strings.Contains(s, "failed to build"):
		x.Reason = "پیکربندی پذیرفته نشد"
		x.Detail = "هسته نتوانست تنظیمات را بارگذاری کند."
		x.Action = "اعتبار تنظیمات را با همین نسخهٔ هسته بررسی کنید."
	}
	return x
}
func noteExit(pid int, version, reason, line string, report []byte) {
	x := diagnose(pid, version, reason, line, report)
	path := incidentPath()
	incidents.save(path, x, false)
	if runtime.GOOS == "linux" && strings.Contains(reason, "killed") {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			b, _ := exec.CommandContext(ctx, "journalctl", "-k", "--since", fmt.Sprintf("@%d", x.At/1000-60), "--until", fmt.Sprintf("@%d", x.At/1000+1), "--no-pager", "-n", "300").Output()
			if strings.Contains(strings.ToLower(string(b)), fmt.Sprintf("out of memory: killed process %d (xray", pid)) {
				x.Reason = "کمبود حافظه (OOM)"
				x.Detail = "کرنل ثبت کرده که به دلیل کمبود حافظه همین پردازش Xray را بسته است."
				x.Action = "حافظهٔ آزاد، سواپ و سقف حافظهٔ سرویس را بررسی کنید."
				incidents.save(path, x, true)
			}
		}()
	}
}
