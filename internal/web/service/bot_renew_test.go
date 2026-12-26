package service

import (
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"testing"
	"time"
)

func TestBotRenewDisabledClient(t *testing.T) {
	for _, reset := range []bool{false, true} {
		t.Run(map[bool]string{true: "reset", false: "add"}[reset], func(t *testing.T) {
			setupBulkDB(t)
			s := &ClientService{}
			in := &InboundService{}
			now := time.Now().UnixMilli()
			email := "expired@bot"
			ib := seedLocalDisabledClient(t, s, 52551, "", email, 500, now-reenableDay, 200, 300)
			old := lookupClientRecord(t, email)
			c := model.Client{Email: email, ID: old.UUID, SubID: old.SubID, Enable: true, ExpiryTime: now + 30*reenableDay, TotalGB: 900}
			if reset {
				c.TotalGB = 300
			}
			if _, err := s.UpdateByEmail(in, email, c, 2); err != nil {
				t.Fatal(err)
			}
			if reset {
				if _, err := s.ResetTrafficByEmail(in, email); err != nil {
					t.Fatal(err)
				}
			}
			assertEnableEverywhere(t, s, in, ib.Id, email, true)
			r := lookupClientRecord(t, email)
			tr := trafficOf(t, email)
			if r.UUID != old.UUID || r.SubID != old.SubID || r.LimitHwid != 2 || r.TotalGB != c.TotalGB || r.ExpiryTime != c.ExpiryTime || tr.Total != c.TotalGB || tr.ExpiryTime != c.ExpiryTime || tr.Up+tr.Down != map[bool]int64{true: 0, false: 500}[reset] {
				t.Fatal("renewal inconsistency", r, tr)
			}
		})
	}
}
