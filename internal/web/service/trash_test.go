package service

import (
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
	"strconv"
	"testing"
	"time"
)

func TestTrashRoundtrip(t *testing.T) {
	setupBulkDB(t)
	s := &ClientService{}
	ib := &InboundService{}
	c := model.Client{Email: "trash-test", ID: "aaaaaaaa-1111-4000-8000-000000000001", Enable: true, SubID: "trash-sub", TotalGB: 500}
	for _, port := range []int{23471, 23472} {
		v := mkInbound(t, port, model.VLESS, clientsSettings(t, []model.Client{c}))
		if e := s.SyncInbound(nil, v.Id, []model.Client{c}); e != nil {
			t.Fatal(e)
		}
	}
	db := database.GetDB()
	if e := db.Where("email=?", c.Email).Assign(xray.ClientTraffic{Up: 55, Email: c.Email, Enable: true}).FirstOrCreate(&xray.ClientTraffic{}).Error; e != nil {
		t.Fatal(e)
	}
	if _, e := s.DeleteByEmail(ib, c.Email, false); e != nil {
		t.Fatal(e)
	}
	var row model.ClientTrash
	if e := db.First(&row).Error; e != nil {
		t.Fatal(e)
	}
	if rows, err := TrashSummaries(); err != nil || len(rows) != 1 || rows[0].Remaining == nil || *rows[0].Remaining != 445 {
		t.Fatalf("trash remaining: %+v %v", rows, err)
	}
	if result, e := RestoreAllTrash([]int64{row.ID + 1, row.ID}); e != nil || result.Restored != 1 || result.Failed != 1 {
		t.Fatal(result, e)
	}
	if rows, e := CheckAccounts(); e != nil || len(rows) != 2 {
		t.Fatalf("diagnostic: %v %v", rows, e)
	}
	r := lookupClientRecord(t, c.Email)
	ids, _ := s.GetInboundIdsForRecord(r.Id)
	var ct xray.ClientTraffic
	if len(ids) != 2 || r.UUID != c.ID || r.SubID != c.SubID || db.Where("email=?", c.Email).First(&ct).Error != nil || ct.Up != 55 || RestoreDeleted(row.ID) == nil {
		t.Fatal("restore mismatch")
	}
}

func TestTrashBotRenew(t *testing.T) {
	for _, reset := range []bool{false, true} {
		t.Run(map[bool]string{false: "add", true: "reset"}[reset], func(t *testing.T) {
			setupBulkDB(t)
			s := &ClientService{}
			db := database.GetDB()
			c := model.Client{Email: "example", ID: "aaaaaaaa-1111-4000-8000-000000000001", Enable: true, SubID: "mysub", TotalGB: 500}
			v := mkInbound(t, 23473, model.VLESS, clientsSettings(t, []model.Client{c}))
			if e := s.SyncInbound(nil, v.Id, []model.Client{c}); e != nil {
				t.Fatal(e)
			}
			if e := db.Where("email=?", c.Email).Assign(xray.ClientTraffic{Up: 55, Down: 120, Email: c.Email, Enable: true, Total: 500}).FirstOrCreate(&xray.ClientTraffic{}).Error; e != nil {
				t.Fatal(e)
			}
			if _, e := s.DeleteByEmail(&InboundService{}, c.Email, reset); e != nil {
				t.Fatal(e)
			}
			if _, e := TrashUsage(TrashIdentity{c.Email, "wrong"}); e == nil {
				t.Fatal("identity")
			}
			k := TrashIdentity{c.Email, c.ID}
			if reset {
				if err := SetTrashPaused(true); err != nil {
					t.Fatal(err)
				}
				now := time.Now().UnixMilli()
				db.Model(&model.Setting{}).Where("key=?", pauseKey).Update("value", strconv.FormatInt(now-86400000, 10))
				db.Model(&model.ClientTrash{}).Where("email=?", c.Email).Update("until", now-3600000)
				PurgeTrash()
				if rows, err := TrashSummaries(); err != nil || len(rows) != 1 {
					t.Fatal(rows, err)
				}
				if u, err := TrashUsage(k); err != nil || u["purgePaused"] != true || u["until"].(int64) <= now {
					t.Fatal(u, err)
				}
			}
			u, e := TrashUsage(k)
			if e != nil || u["up"] != int64(55) || u["totalBytes"] != int64(500) {
				t.Fatal(u, e)
			}
			total, expiry := int64(900), int64(4000000000000)
			req := TrashRenewal{k, u["trashId"].(int64), &total, &expiry, &reset, []int{v.Id, 99999}}
			if s.RenewTrash(req) == nil {
				t.Fatal("bad inbound")
			}
			if _, e := TrashUsage(k); e != nil {
				t.Fatal("failed rollback", e)
			}
			req.InboundIDs = []int{v.Id}
			if e := s.RenewTrash(req); e != nil {
				t.Fatal(e)
			}
			if s.RenewTrash(req) == nil {
				t.Fatal("replayed renewal")
			}
			r := lookupClientRecord(t, c.Email)
			var ct xray.ClientTraffic
			if err := db.Where("email=?", c.Email).First(&ct).Error; err != nil {
				t.Fatal(err)
			}
			if r.UUID != c.ID || r.SubID != c.SubID || !r.Enable || !ct.Enable || r.TotalGB != total || ct.Total != total || ct.ExpiryTime != expiry || r.ExpiryTime != expiry || ct.Up+ct.Down != map[bool]int64{true: 0, false: 175}[reset] {
				t.Fatal(r, ct)
			}
		})
	}
}

func TestTrashResume(t *testing.T) {
	setupBulkDB(t)
	db := database.GetDB()
	now := time.Now().UnixMilli()
	db.Create(&model.Setting{Key: pauseKey, Value: strconv.FormatInt(now-2*retentionMS, 10)})
	db.Create(&model.ClientTrash{Email: "old", Until: now - 2*retentionMS + 60000})
	db.Create(&model.ClientTrash{Email: "new", Until: now + retentionMS})
	db.Create(&model.ClientTrash{Email: "expired", Until: now - 3*retentionMS})
	if err := SetTrashPaused(false); err != nil {
		t.Fatal(err)
	}
	rows, err := TrashSummaries()
	if err != nil || len(rows) != 2 || rows[0].Until-now > retentionMS+5000 || rows[1].Until-now < retentionMS || rows[0].Until != rows[1].Until {
		t.Fatal(rows, err)
	}

	paused, resumed, err := TrashStatus()
	if err != nil || paused || resumed+retentionMS != rows[0].Until {
		t.Fatal(paused, resumed, err)
	}
	if err := SetTrashPaused(false); err != nil {
		t.Fatal(err)
	}
	if _, again, e := TrashStatus(); e != nil || again != resumed {
		t.Fatal("duplicate resume changed clock", again, e)
	}
}
