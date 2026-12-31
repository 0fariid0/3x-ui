package service

import (
	"encoding/json"
	"errors"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"gorm.io/gorm"
	"time"
)

type TrashIdentity struct {
	Email      string `json:"email"`
	Credential string `json:"credential"`
}
type TrashRenewal struct {
	TrashIdentity
	TrashID    int64  `json:"trashId"`
	Total      *int64 `json:"totalBytes"`
	Expiry     *int64 `json:"expiryTime"`
	Reset      *bool  `json:"resetUsage"`
	InboundIDs []int  `json:"inboundIds"`
}

var errTrashIdentity = errors.New("نسخهٔ معتبر سرویس در سطل زباله پیدا نشد")

func (k TrashIdentity) matches(r model.ClientRecord) bool {
	return k.Email != "" && k.Email == r.Email && k.Credential != "" && k.Credential != "0" &&
		(k.Credential == r.UUID || k.Credential == r.Password || k.Credential == r.Auth || k.Credential == r.Secret)
}

// Return only usage and the single-use trash ID, never the serialized record.
func TrashUsage(k TrashIdentity) (map[string]any, error) {
	db := database.GetDB()
	var active int64
	if err := db.Model(&model.ClientRecord{}).Where("email=?", k.Email).Count(&active).Error; err != nil {
		return nil, err
	}
	if active != 0 {
		return nil, errTrashIdentity
	}
	start, err := trashPause(db)
	if err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	cutoff := now
	if start > 0 {
		cutoff = start
	}
	var row model.ClientTrash
	if err := db.Where("email=? AND until>?", k.Email, cutoff).Order("id DESC").First(&row).Error; err != nil {
		if database.IsNotFound(err) {
			return map[string]any{"absent": true, "purgePaused": start > 0}, nil
		}
		return nil, err
	}
	var d deletedClient
	if json.Unmarshal([]byte(row.Snapshot), &d) != nil || !k.matches(d.Record) || d.Traffic.Email != k.Email {
		return nil, errTrashIdentity
	}
	if start > 0 {
		row.Until = now + min(retentionMS, row.Until-start)
	}
	return map[string]any{"purgePaused": start > 0, "trashId": row.ID, "until": row.Until, "email": row.Email, "totalBytes": d.Record.TotalGB, "up": d.Traffic.Up, "down": d.Traffic.Down, "expiryTime": d.Record.ExpiryTime, "lastOnline": d.Traffic.LastOnline, "enable": false}, nil
}

func (s *ClientService) RenewTrash(req TrashRenewal) error {
	if req.TrashID <= 0 || req.Total == nil || req.Expiry == nil || req.Reset == nil || *req.Total < 0 || *req.Expiry < 0 || len(req.InboundIDs) == 0 || len(req.InboundIDs) > 512 {
		return errors.New("اطلاعات تمدید ناقص است")
	}
	return restoreDeleted(req.TrashID, &req, s.auditSource)
}

func (req *TrashRenewal) prepare(tx *gorm.DB, row model.ClientTrash, d *deletedClient, source string) error {
	old := d.Record
	if !req.matches(old) || row.Email != old.Email || d.Traffic.Email != old.Email {
		return errTrashIdentity
	}
	var newer int64
	if err := tx.Model(&model.ClientTrash{}).Where("email=? AND id>?", old.Email, row.ID).Count(&newer).Error; err != nil {
		return err
	}
	if newer != 0 {
		return errTrashIdentity
	}
	if *req.Expiry != 0 && *req.Expiry <= time.Now().UnixMilli() {
		return errors.New("انقضای جدید معتبر نیست")
	}
	if *req.Reset {
		if err := recordClientTrafficChange(tx, d.Traffic, 0, 0, "traffic_reset"); err != nil {
			return err
		}
		d.Traffic.Up, d.Traffic.Down = 0, 0
	}
	if *req.Total > 0 && d.Traffic.Up+d.Traffic.Down >= *req.Total {
		return errors.New("حجم نهایی کمتر یا مساوی مصرف قبلی است")
	}
	links := map[int]model.ClientInbound{}
	for _, l := range d.Links {
		links[l.InboundId] = l
	}
	d.Links = nil
	seen := map[int]bool{}
	for _, id := range req.InboundIDs {
		if id <= 0 || seen[id] {
			return errors.New("شناسه اینباند نامعتبر")
		}
		seen[id] = true
		l := links[id]
		l.InboundId = id
		d.Links = append(d.Links, l)
	}
	d.Record.TotalGB, d.Record.ExpiryTime, d.Record.Enable = *req.Total, *req.Expiry, true
	d.Record.UpdatedAt = time.Now().UnixMilli()
	d.Traffic.Total, d.Traffic.ExpiryTime, d.Traffic.Enable, d.Traffic.InboundId = *req.Total, *req.Expiry, true, req.InboundIDs[0]
	if err := recordClientLimitChange(tx, old, d.Record, source); err != nil {
		return err
	}
	event := stateEvent(old.Email, true, "بازیابی و تمدید · "+source)
	return tx.Create(&event).Error
}
