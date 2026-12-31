package service

import (
	"encoding/json"
	"errors"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
	"gorm.io/gorm"
	"time"
)

type deletedClient struct {
	Record  model.ClientRecord
	Links   []model.ClientInbound
	Traffic xray.ClientTraffic
}

func PurgeTrash() {
	_ = runSerializedTx(func(tx *gorm.DB) error {
		start, err := trashPause(tx)
		if err != nil || start > 0 {
			return err
		}
		return tx.Where("until <= ?", time.Now().UnixMilli()).Delete(&model.ClientTrash{}).Error
	})
}
func snapshots(ids []int) (map[int]model.ClientTrash, error) {
	out := map[int]model.ClientTrash{}
	db := database.GetDB()
	for _, batch := range chunkInts(ids, sqlInChunk) {
		var records []model.ClientRecord
		var links []model.ClientInbound
		var stats []xray.ClientTraffic
		if err := db.Where("id IN ?", batch).Find(&records).Error; err != nil {
			return nil, err
		}
		if err := db.Where("client_id IN ?", batch).Find(&links).Error; err != nil {
			return nil, err
		}
		emails := []string{}
		for _, r := range records {
			emails = append(emails, r.Email)
		}
		if err := db.Where("email IN ?", emails).Find(&stats).Error; err != nil {
			return nil, err
		}
		for _, r := range records {
			d := deletedClient{Record: r}
			for _, l := range links {
				if l.ClientId == r.Id {
					d.Links = append(d.Links, l)
				}
			}
			for _, v := range stats {
				if v.Email == r.Email {
					d.Traffic = v
				}
			}
			raw, err := json.Marshal(d)
			if err != nil {
				return nil, err
			}
			out[r.Id] = model.ClientTrash{Email: r.Email, Until: time.Now().Add(7 * 24 * time.Hour).UnixMilli(), Snapshot: string(raw)}
		}
	}
	return out, nil
}
func saveDeleted(tx *gorm.DB, rows map[int]model.ClientTrash, ids []int) error {
	list := []model.ClientTrash{}
	for _, id := range ids {
		if r, ok := rows[id]; ok {
			list = append(list, r)
		}
	}
	if len(list) == 0 {
		return nil
	}
	return tx.CreateInBatches(&list, 100).Error
}
func RestoreDeleted(id int64) error { return restoreDeleted(id, nil, "") }
func restoreDeleted(id int64, req *TrashRenewal, source string) error {
	return restoreOne(id, req, source, true)
}
func restoreOne(id int64, req *TrashRenewal, source string, restart bool) error {
	var email string
	err := runSerializedTx(func(tx *gorm.DB) error {
		var row model.ClientTrash
		if e := tx.Where("id=? AND until > (?)", id, trashCutoff(tx)).First(&row).Error; e != nil {
			return e
		}
		var d deletedClient
		if e := json.Unmarshal([]byte(row.Snapshot), &d); e != nil {
			return e
		}
		if req != nil {
			if err := req.prepare(tx, row, &d, source); err != nil {
				return err
			}
		}
		r := d.Record
		email = r.Email
		if email == "" || len(d.Links) == 0 {
			return errors.New("اینباند قبلی در دسترس نیست")
		}
		var n int64
		if e := tx.Model(&model.ClientRecord{}).Where("email=? OR (sub_id<>'' AND sub_id=?) OR (uuid<>'' AND uuid=?)", email, r.SubID, r.UUID).Count(&n).Error; e != nil {
			return e
		}
		if n != 0 {
			return errors.New("نام، شناسه یا اشتراک قبلاً استفاده شده است")
		}
		if res := tx.Delete(&row); res.Error != nil || res.RowsAffected != 1 {
			return errors.New("درخواست تکراری")
		}
		r.Id = 0
		if e := tx.Create(&r).Error; e != nil {
			return e
		}
		if !d.Record.Enable {
			r.Enable = false
			if e := tx.Model(&r).Update("enable", false).Error; e != nil {
				return e
			}
		}
		for _, l := range d.Links {
			var ib model.Inbound
			if e := tx.First(&ib, l.InboundId).Error; e != nil {
				return errors.New("اینباند قبلی حذف شده است")
			}
			if req != nil {
				c := *r.ToClient()
				if !ib.Enable || (&ClientService{}).fillProtocolDefaults(&c, &ib) != nil || c.ID != r.UUID || c.Password != r.Password || c.Auth != r.Auth || c.Secret != r.Secret {
					return errors.New("اینباند غیرفعال یا ناسازگار با کانفیگ")
				}
			}
			var settings map[string]json.RawMessage
			var clients []json.RawMessage
			if json.Unmarshal([]byte(ib.Settings), &settings) != nil || settings == nil {
				return errors.New("تنظیمات نامعتبر")
			}
			if v := settings["clients"]; len(v) > 0 && json.Unmarshal(v, &clients) != nil {
				return errors.New("فهرست نامعتبر")
			}
			for _, v := range clients {
				var old model.Client
				if json.Unmarshal(v, &old) != nil || old.Email == email {
					return errors.New("تداخل کاربر در اینباند")
				}
			}
			c := clientWithInboundFlow(*r.ToClient(), &ib)
			if l.FlowOverride != "" {
				c.Flow = l.FlowOverride
			}
			b, e := json.Marshal(c)
			if e != nil {
				return e
			}
			settings["clients"], _ = json.Marshal(append(clients, b))
			buf, e := json.Marshal(settings)
			if e != nil {
				return e
			}
			prev := ib.Settings
			ib.Settings = string(buf)
			if e := commitInboundClientSettings(tx, &ib, prev); e != nil {
				return e
			}
			l.ClientId = r.Id
			if e := tx.Create(&l).Error; e != nil {
				return e
			}
			if ib.NodeID != nil {
				if e := (&NodeService{}).MarkNodeDirtyTx(tx, *ib.NodeID); e != nil {
					return e
				}
			}
		}
		t := d.Traffic
		t.Id = 0
		if t.Email == "" {
			t.Email = email
			t.Enable = r.Enable
			t.Total = r.TotalGB
			t.ExpiryTime = r.ExpiryTime
			t.InboundId = d.Links[0].InboundId
		}
		query := tx.Where("email=?", email)
		if req != nil {
			query = query.Assign(map[string]any{"enable": true, "total": t.Total, "expiry_time": t.ExpiryTime, "up": t.Up, "down": t.Down, "inbound_id": t.InboundId})
		}
		if e := query.FirstOrCreate(&t).Error; e != nil {
			return e
		}
		return tx.Create(&model.ClientEvent{Email: email, Kind: "restored", Summary: "بازیابی از سطل زباله"}).Error
	})
	if err == nil {
		withdrawClientTombstones(email)
		if restart {
			(&XrayService{}).SetToNeedRestart()
		}
	}
	return err
}

// Only expose quota information, never the saved credentials.
type TrashSummary struct {
	ID        int64
	Email     string
	Until     int64
	Remaining *int64
	Unlimited bool
}

func TrashSummaries() ([]TrashSummary, error) {
	db := database.GetDB()
	out := []TrashSummary{}
	var batch []model.ClientTrash
	err := db.Where("until > (?)", trashCutoff(db)).FindInBatches(&batch, 100, func(_ *gorm.DB, _ int) error {
		for _, row := range batch {
			item := TrashSummary{ID: row.ID, Email: row.Email, Until: row.Until}
			var d deletedClient
			if json.Unmarshal([]byte(row.Snapshot), &d) == nil && d.Record.Email == row.Email {
				if d.Record.TotalGB == 0 {
					item.Unlimited = true
				} else if d.Record.TotalGB > 0 && d.Traffic.Email == row.Email {
					left := max(int64(0), d.Record.TotalGB-d.Traffic.Up-d.Traffic.Down)
					item.Remaining = &left
				}
			}
			out = append(out, item)
		}
		return nil
	}).Error
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, err
}
