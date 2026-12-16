package service

import (
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
	"testing"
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
	if e := RestoreDeleted(row.ID); e != nil {
		t.Fatal(e)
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
