package sub

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func usageMetadata(header, title, message string, now time.Time) (string, string) {
	if !strings.Contains(title, "{") && !strings.Contains(message, "{") {
		return title, message
	}
	var up, down, total, expiry int64
	if n, err := fmt.Sscanf(header, "upload=%d; download=%d; total=%d; expire=%d", &up, &down, &total, &expiry); err != nil || n != 4 {
		return title, message
	}
	size := func(n int64) string { return fmt.Sprintf("%.2f GiB", float64(n)/(1<<30)) }
	used := up + down
	limit, left, days := "∞", "∞", "∞"
	if total > 0 {
		limit = size(total)
		left = size(max(total-used, 0))
	}
	if expiry > 0 {
		days = strconv.FormatInt(max(0, (expiry-now.Unix()+86399)/86400), 10)
	}
	vars := strings.NewReplacer("{USED}", size(used), "{LEFT}", left, "{TOTAL}", limit, "{DAYS}", days)
	return vars.Replace(title), vars.Replace(message)
}
