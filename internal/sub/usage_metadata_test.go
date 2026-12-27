package sub

import (
	"testing"
	"time"
)

func TestUsageMetadata(t *testing.T) {
	for _, c := range []struct{ header, want string }{
		{"upload=1073741824; download=0; total=0; expire=0", "1.00 GiB ∞ ∞ ∞"},
		{"upload=1073741824; download=0; total=536870912; expire=1001", "1.00 GiB 0.00 GiB 0.50 GiB 1"},
		{"invalid", "{USED} {LEFT} {TOTAL} {DAYS}"},
	} {
		title, msg := usageMetadata(c.header, "fixed", "{USED} {LEFT} {TOTAL} {DAYS}", time.Unix(1000, 0))
		if title != "fixed" || msg != c.want {
			t.Fatal(title, msg)
		}
	}
}
