package session

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sync"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/logger"
)

const sidKey = "PANEL_SESSION"

func Digest(c *gin.Context) string {
	raw, _ := sessions.Default(c).Get(sidKey).(string)
	if raw == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

var validLabel = regexp.MustCompile("^[A-Za-z0-9._-]{1,48}$")

func botLabel(c *gin.Context) string {
	label := c.GetHeader("X-Panel-Bot")
	if validLabel.MatchString(label) {
		return label
	}
	return ""
}

func start(c *gin.Context, u *model.User) error {
	raw, err := newCSRFToken()
	if err != nil {
		return err
	}
	s := sessions.Default(c)
	old := Digest(c)
	s.Set(sidKey, raw)
	now := time.Now().Unix()
	ttl := c.GetInt("panelTTL")
	if ttl <= 0 {
		ttl = 30 * 86400
	}
	ip := c.GetString("panelIP")
	agent := []rune(c.Request.UserAgent())
	row := model.PanelSession{BotLabel: botLabel(c), UserID: u.Id, Epoch: u.LoginEpoch, Digest: Digest(c), IP: ip, LastIP: ip, Peer: c.Request.RemoteAddr, Agent: string(agent[:min(len(agent), 512)]), Started: now, Seen: now, Expires: now + int64(ttl)}
	db := database.GetDB()
	if err = db.Create(&row).Error; err != nil {
		return err
	}
	if err = s.Save(); err != nil {
		db.Delete(&row)
		return err
	}
	if old != "" {
		if err := End(u.Id, old, "ورود مجدد"); err != nil {
			logger.Warning("session replacement:", err)
		}
	}
	db.Where("expires < ? OR (ended > 0 AND ended < ?)", now-30*86400, now-30*86400).Delete(&model.PanelSession{})
	return nil
}

func valid(c *gin.Context, u *model.User) bool {
	key := Digest(c)
	if key == "" {
		return false
	}
	db := database.GetDB()
	now := time.Now().Unix()
	var row model.PanelSession
	if db.Where("digest = ? AND user_id = ? AND epoch = ? AND ended = 0 AND expires > ?", key, u.Id, u.LoginEpoch, now).Take(&row).Error != nil {
		return false
	}
	c.Set("panelSessionID", int(row.ID))
	c.Set("panelBot", row.BotLabel)
	ip := c.GetString("panelIP")
	if now-row.Seen >= 60 || ip != row.LastIP {
		db.Model(&row).Where("ended = 0").Updates(map[string]any{"seen": now, "last_ip": ip})
	}
	return true
}

type socket struct{ close func() }

var streams sync.Map

func Track(c *gin.Context, closeConn func()) func() {
	key := Digest(c)
	link := &socket{closeConn}
	streams.Store(link, key)
	if !IsLogin(c) {
		closeConn()
	}
	return func() { streams.Delete(link) }
}
func End(uid int, key, reason string) error {
	if key == "" {
		return nil
	}
	res := database.GetDB().Model(&model.PanelSession{}).Where("user_id = ? AND digest = ? AND ended = 0", uid, key).Updates(map[string]any{"ended": time.Now().Unix(), "reason": reason})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected > 0 {
		streams.Range(func(k, v any) bool {
			if v == key {
				k.(*socket).close()
			}
			return true
		})
	}
	return nil
}
