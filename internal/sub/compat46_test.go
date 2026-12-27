package sub

import (
	"encoding/base64"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
	"strings"
	"testing"
	"time"
)

func TestOptionalHwidReplacement(t *testing.T) {
	r, id := initHwidSubRouter(t, 1)
	if err := database.GetDB().Create(&model.Setting{Key: "subHwidRejectWithConfig", Value: "true"}).Error; err != nil {
		t.Fatal(err)
	}
	for path, marker := range map[string]string{"/json/": "blackhole", "/clash/": "REJECT", "/sub/": "192.0.2.1"} {
		rec := requestSub(t, r, "GET", path+id, "", "v2rayN")
		body := rec.Body.String()
		if raw, err := base64.StdEncoding.DecodeString(body); err == nil {
			body = string(raw)
		}
		if rec.Code != 200 || !strings.Contains(body, marker) || strings.Contains(body, "11111111-2222") || strings.Contains(body, "route@example.com") {
			t.Errorf("%s unexpected status or replacement: %d", path, rec.Code)
		}
	}
}
func TestInclusiveCalendarHeader(t *testing.T) {
	tz := time.FixedZone("Tehran", 12600)
	ts := time.Date(2027, 1, 1, 0, 0, 0, 0, tz)
	s := SubService{subCalendarExpireInclusive: true, calendarExpireLocation: tz}
	tr := xray.ClientTraffic{ExpiryTime: ts.UnixMilli(), ResetDay: 1}
	if !strings.HasSuffix(s.subscriptionUserinfo(tr), "expire=1798748999") {
		t.Fatal(s.subscriptionUserinfo(tr))
	}
	tr.ResetDay = 0
	if !strings.HasSuffix(s.subscriptionUserinfo(tr), "expire=1798749000") {
		t.Fatal("interval plan changed")
	}
}
