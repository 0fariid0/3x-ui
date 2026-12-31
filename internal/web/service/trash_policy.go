package service

import (
	"errors"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"gorm.io/gorm"
	"strconv"
	"time"
)

const pauseKey = "trashPausedAt"
const retentionMS = int64(7 * 24 * time.Hour / time.Millisecond)

func trashPause(db *gorm.DB) (int64, error) {
	var s model.Setting
	if err := db.Where("key = ?", pauseKey).Limit(1).Find(&s).Error; err != nil {
		return 0, err
	}
	if s.Key == "" {
		return 0, nil
	}
	return strconv.ParseInt(s.Value, 10, 64)
}

func TrashPaused() (bool, error) {
	v, e := trashPause(database.GetDB())
	return v > 0, e
}

// The cutoff is frozen for all readers, including the bot and the hourly purge.
func trashCutoff(db *gorm.DB) *gorm.DB {
	return db.Model(&model.Setting{}).Select("COALESCE(MAX(CAST(value AS BIGINT)), ?)", time.Now().UnixMilli()).Where("key = ?", pauseKey)
}

func SetTrashPaused(pause bool) error {
	return runSerializedTx(func(tx *gorm.DB) error {
		start, err := trashPause(tx)
		if err != nil {
			return err
		}
		if pause == (start > 0) {
			return nil
		}
		now := time.Now().UnixMilli()
		if pause {
			return tx.Create(&model.Setting{Key: pauseKey, Value: strconv.FormatInt(now, 10)}).Error
		}
		// Rows added during a pause get at most seven days on resume.
		delta := max(now-start, int64(0))
		if err := tx.Model(&model.ClientTrash{}).Where("until > ?", start).UpdateColumn("until", gorm.Expr("CASE WHEN until > ? THEN ? ELSE until + ? END", start+retentionMS, now+retentionMS, delta)).Error; err != nil {
			return err
		}
		return tx.Where("key = ?", pauseKey).Delete(&model.Setting{}).Error
	})
}

type RestoreResult struct{ Restored, Failed int }

func RestoreAllTrash(ids []int64) (RestoreResult, error) {
	var result RestoreResult
	if len(ids) == 0 {
		return result, errors.New("فهرست خالی است")
	}
	// Only restore the snapshot the operator confirmed. Newest records win.
	seen := make(map[int64]bool)
	for _, id := range ids {
		if id <= 0 || seen[id] {
			return result, errors.New("شناسه نامعتبر")
		}
		seen[id] = true
	}
	for _, id := range ids {
		if err := restoreOne(id, nil, "", false); err != nil {
			result.Failed++
		} else {
			result.Restored++
		}
	}
	if result.Restored > 0 {
		(&XrayService{}).SetToNeedRestart()
	}
	return result, nil
}
