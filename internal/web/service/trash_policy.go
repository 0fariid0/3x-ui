package service

import (
	"errors"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"gorm.io/gorm"
	"strconv"
	"time"
)

const resumeKey = "trashResumedAt"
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

// Read both fields from one snapshot so a concurrent resume cannot split them.
func TrashStatus() (bool, int64, error) {
	var settings []model.Setting
	if err := database.GetDB().Where("key IN ?", []string{pauseKey, resumeKey}).Find(&settings).Error; err != nil {
		return false, 0, err
	}
	var paused bool
	var resumed int64
	for _, s := range settings {
		v, err := strconv.ParseInt(s.Value, 10, 64)
		if err != nil {
			return false, 0, err
		}
		if s.Key == pauseKey {
			paused = v > 0
		} else {
			resumed = v
		}
	}
	return paused, resumed, nil
}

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
		// Restart a full window only for recoverable snapshots. Do not revive expired rows.
		if err := tx.Model(&model.ClientTrash{}).Where("until > ?", start).UpdateColumn("until", now+retentionMS).Error; err != nil {
			return err
		}
		if err := tx.Where("key = ?", resumeKey).Delete(&model.Setting{}).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.Setting{Key: resumeKey, Value: strconv.FormatInt(now, 10)}).Error; err != nil {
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
