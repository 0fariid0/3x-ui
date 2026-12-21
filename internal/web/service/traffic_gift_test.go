package service

import (
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"testing"
)

func TestTrafficGift(t *testing.T) {
	setupBulkDB(t)
	db := database.GetDB()
	s := &ClientService{}
	for i, name := range []string{"a", "b", "free"} {
		total := int64(10 << 30)
		if i == 2 {
			total = 0
		}
		seedLocalDisabledClient(t, s, 52561+i, "", name, total, 0, 234, 789)
	}
	opts, err := GiftOptions()
	if err != nil {
		t.Fatal(err)
	}
	rows := opts["rows"].([]GiftRow)
	if len(rows) != 3 {
		t.Fatal(rows)
	}
	req := GiftRequest{ID: opts["token"].(string), Amount: 50 << 30}
	var free GiftTarget
	for _, row := range rows {
		if row.Total > 0 {
			req.Targets = append(req.Targets, row.GiftTarget)
		} else {
			free = row.GiftTarget
		}
	}
	bad := req
	bad.Targets = append(bad.Targets, free)
	if _, err = s.ApplyGift(bad); err == nil {
		t.Fatal("unlimited accepted")
	}
	if res, e := s.ApplyGift(req); e != nil || res.Changed != 2 {
		t.Fatal(res, e)
	}
	if _, e := s.ApplyGift(req); e == nil {
		t.Fatal("duplicate")
	}
	if trafficOf(t, "a").Total != 60<<30 {
		t.Fatal("not applied")
	}
	if _, _, e := s.BulkAdjust(&InboundService{}, []string{"b"}, 0, 5<<30, ""); e != nil {
		t.Fatal(e)
	}
	undo := GiftRequest{ID: req.ID, Undo: true}
	res, e := s.ApplyGift(undo)
	if e != nil || res.Changed != 1 || len(res.Skipped) != 1 || res.Skipped[0] != "b" {
		t.Fatal(res, e)
	}
	a := trafficOf(t, "a")
	if a.Total != 10<<30 || a.Up != 234 || a.Down != 789 || a.Enable || trafficOf(t, "b").Total != 65<<30 {
		t.Fatal(a)
	}
	if _, e = s.ApplyGift(undo); e == nil {
		t.Fatal("double undo")
	}
	opts, err = GiftOptions()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range opts["rows"].([]GiftRow) {
		if row.Email == "a" {
			req.Targets = []GiftTarget{row.GiftTarget}
		}
	}
	req.ID = opts["token"].(string)
	if _, e = s.ApplyGift(req); e != nil {
		t.Fatal(e)
	}
	if e = db.Model(&model.TrafficGift{}).Where("id = ?", req.ID).Update("expires", 1).Error; e != nil {
		t.Fatal(e)
	}
	req.Undo = true
	if _, e = s.ApplyGift(req); e == nil {
		t.Fatal("expired undo")
	}
}
