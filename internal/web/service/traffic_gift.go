package service

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
	"gorm.io/gorm"
)

type GiftTarget struct {
	Expiry int64  `json:"expiry"`
	ID     int    `json:"id"`
	Email  string `json:"email"`
	Total  int64  `json:"total"`
	Born   int64  `json:"born"`
}
type GiftRow struct {
	GiftTarget  `gorm:"embedded"`
	Unavailable bool `json:"unavailable"`
	Pinned      bool `json:"pinned"`
	Enabled     bool `json:"enabled"`

	Used int64  `json:"used"`
	Team string `json:"team"`
}
type GiftRequest struct {
	Days    int64        `json:"days"`
	ID      string       `json:"id"`
	Amount  int64        `json:"amount"`
	Targets []GiftTarget `json:"targets"`
	Undo    bool         `json:"undo"`
}
type GiftResult struct {
	Changed int      `json:"changed"`
	Skipped []string `json:"skipped"`
}

func GiftOptions() (map[string]any, error) {
	db := database.GetDB()
	now := time.Now().UnixMilli()
	var rows []GiftRow
	err := db.Table("clients c").Select("c.id, c.email, c.total_gb AS total, c.created_at AS born, c.pinned, (c.enable AND COALESCE(t.enable, false)) AS enabled, (t.id IS NULL OR t.total <> c.total_gb OR NOT EXISTS (SELECT 1 FROM client_inbounds l WHERE l.client_id=c.id)) AS unavailable, c.expiry_time AS expiry, COALESCE(t.up + t.down,0) AS used, c.group_name AS team").
		Joins("LEFT JOIN client_traffics t ON t.email=c.email").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	var history []model.TrafficGift
	if err = db.Omit("snapshot").Where("expires > ?", now).Order("issued DESC").Find(&history).Error; err != nil {
		return nil, err
	}
	return map[string]any{"rows": rows, "history": history, "token": uuid.NewString(), "now": now}, nil
}

var errGiftConflict = errors.New("اطلاعات کانفیگ تغییر کرده است. فهرست را دوباره بارگذاری کنید")

func (s *ClientService) ApplyGift(req GiftRequest) (GiftResult, error) {
	var result GiftResult
	if _, err := uuid.Parse(req.ID); err != nil {
		return result, err
	}
	err := runSerializedTx(func(tx *gorm.DB) error {
		now := time.Now().UnixMilli()
		gift := model.TrafficGift{ID: req.ID, Amount: req.Amount, Days: req.Days, Issued: now, Expires: now + int64(6*time.Hour/time.Millisecond)}
		if req.Undo {
			gift.Amount = 0
			gift.Days = 0
			if err := tx.Where("id = ? AND expires > ? AND reverted = ?", req.ID, now, false).First(&gift).Error; err != nil {
				return errors.New("مهلت برگشت تمام شده یا قبلاً برگشت خورده است")
			}
			if err := json.Unmarshal([]byte(gift.Snapshot), &req.Targets); err != nil {
				return err
			}
			lock := tx.Model(&gift).Where("reverted = ?", false).Updates(map[string]any{"reverted": true, "snapshot": ""})
			if lock.Error != nil {
				return lock.Error
			}
			if lock.RowsAffected != 1 {
				return errGiftConflict
			}
		} else {
			if (req.Amount == 0) == (req.Days == 0) || req.Days < -10000 || req.Days > 10000 || req.Amount < -(10000<<30) || req.Amount > 10000<<30 || len(req.Targets) == 0 {
				return errors.New("مقدار یا فهرست هدیه معتبر نیست")
			}
			if err := tx.Where("expires <= ?", now).Delete(&model.TrafficGift{}).Error; err != nil {
				return err
			}
			if err := tx.Create(&gift).Error; err != nil {
				return err
			}
		}
		// Validate the reviewed identities, including creation time, before writing.
		days := gift.Days != 0
		clientCol, trafficCol, field := "total_gb", "total", "totalGB"
		if days {
			clientCol, trafficCol, field = "expiry_time", "expiry_time", "expiryTime"
		}
		ids := make([]int, 0, len(req.Targets))
		want := map[int]GiftTarget{}
		for _, v := range req.Targets {
			if _, dup := want[v.ID]; dup || v.ID <= 0 || (!days && (v.Total <= 0 || v.Total > (1<<53)-1-gift.Amount || v.Total+gift.Amount <= 0)) || (days && (v.Expiry == 0 || v.Expiry > 253402300799999 || v.Expiry < -253402300799999)) {
				return errGiftConflict
			}
			want[v.ID] = v
			ids = append(ids, v.ID)
		}
		records := map[int]model.ClientRecord{}
		links := map[int][]int{}
		for _, batch := range chunkInts(ids, sqlInChunk) {
			var rows []model.ClientRecord
			if err := tx.Where("id IN ?", batch).Find(&rows).Error; err != nil {
				return err
			}
			for _, r := range rows {
				records[r.Id] = r
			}
			var mappings []model.ClientInbound
			if err := tx.Where("client_id IN ?", batch).Find(&mappings).Error; err != nil {
				return err
			}
			for _, m := range mappings {
				links[m.ClientId] = append(links[m.ClientId], m.InboundId)
			}
		}
		type change struct{ before, after int64 }
		byInbound := map[int]map[string]change{}
		for _, v := range req.Targets {
			r := records[v.ID]
			from, to := v.Total, v.Total+gift.Amount
			current := r.TotalGB
			if days {
				current = r.ExpiryTime
				from = v.Expiry
				to = from + gift.Days*86400000
				if from < 0 {
					to = from - gift.Days*86400000
				}
				if (from < 0 && to >= 0) || (from > 0 && to <= 0) || to > 253402300799999 {
					return errors.New("مدت اشتراک نامعتبر است")
				}
			}
			if req.Undo {
				from, to = to, from
			}
			if r.Email != v.Email || r.CreatedAt != v.Born || current != from || len(links[v.ID]) == 0 {
				if !req.Undo {
					return errGiftConflict
				}
				result.Skipped = append(result.Skipped, v.Email)
				continue
			}
			upd := tx.Model(&model.ClientRecord{}).Where("id = ? AND email = ? AND "+clientCol+" = ?", v.ID, v.Email, from).Update(clientCol, to)
			if upd.Error != nil {
				return upd.Error
			}
			if upd.RowsAffected != 1 {
				return errGiftConflict
			}
			upd = tx.Model(&xray.ClientTraffic{}).Where("email = ? AND "+trafficCol+" = ?", v.Email, from).UpdateColumn(trafficCol, to)
			if upd.Error != nil {
				return upd.Error
			}
			if upd.RowsAffected != 1 {
				return errGiftConflict
			}
			after := r
			if days {
				after.ExpiryTime = to
			} else {
				after.TotalGB = to
			}
			if err := recordClientLimitChange(tx, r, after, s.auditSource); err != nil {
				return err
			}
			for _, ib := range links[v.ID] {
				if byInbound[ib] == nil {
					byInbound[ib] = map[string]change{}
				}
				byInbound[ib][v.Email] = change{from, to}
			}
			result.Changed++
		}
		for id, changes := range byInbound {
			var ib model.Inbound
			if err := tx.First(&ib, id).Error; err != nil {
				return err
			}
			var settings map[string]json.RawMessage
			var clients []map[string]json.RawMessage
			if err := json.Unmarshal([]byte(ib.Settings), &settings); err != nil {
				return err
			}
			if err := json.Unmarshal(settings["clients"], &clients); err != nil {
				return err
			}
			for _, c := range clients {
				var email string
				if json.Unmarshal(c["email"], &email) != nil {
					continue
				}
				diff, ok := changes[email]
				if !ok {
					continue
				}
				var old int64
				if json.Unmarshal(c[field], &old) != nil || old != diff.before {
					return errGiftConflict
				}
				c[field] = json.RawMessage(strconv.FormatInt(diff.after, 10))
				c["updated_at"] = json.RawMessage(strconv.FormatInt(now, 10))
				delete(changes, email)
			}
			if len(changes) != 0 {
				return errGiftConflict
			}
			raw, err := json.Marshal(clients)
			if err != nil {
				return err
			}
			settings["clients"] = raw
			raw, err = json.Marshal(settings)
			if err != nil {
				return err
			}
			upd := tx.Model(&model.Inbound{}).Where("id = ? AND settings = ?", id, ib.Settings).Update("settings", string(raw))
			if upd.Error != nil {
				return upd.Error
			}
			if upd.RowsAffected != 1 {
				return errGiftConflict
			}
			if ib.NodeID != nil {
				if err := (&NodeService{}).MarkNodeDirtyTx(tx, *ib.NodeID); err != nil {
					return err
				}
			}
		}
		if !req.Undo {
			raw, err := json.Marshal(req.Targets)
			if err != nil {
				return err
			}
			return tx.Model(&gift).Updates(map[string]any{"snapshot": string(raw), "recipients": result.Changed}).Error
		}
		return nil
	})
	if err != nil {
		return GiftResult{}, err
	}
	return result, nil
}
