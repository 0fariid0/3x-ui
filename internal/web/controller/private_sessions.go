package controller

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v3/internal/config"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/logger"
	"github.com/mhsanaei/3x-ui/v3/internal/web/session"
)

func PanelIP(c *gin.Context) string { return getRemoteIp(c) }

func RegisterPrivateSessions(g *gin.RouterGroup) {
	file := filepath.Join(config.GetDBFolderPath(), "sessions-path")
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		var key [16]byte
		rand.Read(key[:])
		data = []byte(hex.EncodeToString(key[:]) + "\n")
		var f *os.File
		f, err = os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if err == nil {
			_, err = f.Write(data)
			f.Close()
		}
	}
	name := strings.TrimSpace(string(data))
	if err != nil || !regexp.MustCompile("^[a-f0-9]{32}$").MatchString(name) {
		logger.Warning("Session page unavailable: check sessions-path file")
		return
	}
	g.GET("/"+name, privateSessions)
	g.POST("/"+name, privateSessions)
}

type sessionView struct {
	model.PanelSession
	Current, Active bool
	Browser, OS     string
}

func describe(agent string) (string, string) {
	browser, osName := "نامشخص", "نامشخص"
	for _, pair := range [][2]string{{"Edg", "Edge"}, {"OPR", "Opera"}, {"Firefox", "Firefox"}, {"FxiOS", "Firefox"}, {"CriOS", "Chrome"}, {"Chrome", "Chrome"}, {"Version", "Safari"}, {"curl", "curl"}, {"python-requests", "Python"}, {"Go-http-client", "Go"}, {"GuzzleHttp", "Guzzle"}} {
		if _, v, ok := strings.Cut(agent, pair[0]+"/"); ok && len(strings.Fields(v)) > 0 {
			browser = pair[1] + " " + strings.Fields(v)[0]
			break
		}
	}
	for _, v := range []string{"Android", "iPhone", "iPad", "Windows", "Mac OS", "Linux"} {
		if strings.Contains(agent, v) {
			osName = v
			break
		}
	}
	return browser, osName
}

type group struct {
	Title string
	Rows  []sessionView
}

func groupViews(rows []sessionView) []group {
	groups := []group{{Title: "مرورگر و نشست‌های شخصی"}}
	indexes := map[string]int{}
	var past []sessionView
	for _, r := range rows {
		if !r.Active {
			past = append(past, r)
			continue
		}
		if r.Current || (r.BotLabel == "" && strings.Contains(r.Agent, "Mozilla/")) {
			groups[0].Rows = append(groups[0].Rows, r)
			continue
		}
		key := r.IP + "|" + r.Agent + "|" + r.BotLabel
		i, ok := indexes[key]
		if !ok {
			title := "برنامه یا ربات احتمالی · " + r.Browser
			if r.BotLabel != "" {
				title = "ربات (نام اعلامی) · " + r.BotLabel
			}
			i = len(groups)
			indexes[key] = i
			groups = append(groups, group{Title: title + " · " + r.IP})
		}
		groups[i].Rows = append(groups[i].Rows, r)
	}
	if len(past) > 0 {
		groups = append(groups, group{Title: "نشست‌های پایان‌یافته", Rows: past})
	}
	return groups
}

//go:embed private_sessions.html
var sessionPage string
var sessionHTML = template.Must(template.New("sessions").Funcs(template.FuncMap{"stamp": func(ts int64) string {
	return time.Unix(ts, 0).In(time.FixedZone("IR", 12600)).Format("2006/01/02 15:04:05")
}}).Parse(sessionPage))

func privateSessions(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; form-action 'self'; base-uri 'none'")
	u := session.GetLoginUser(c)
	db := database.GetDB()
	var owner model.User
	key := session.Digest(c)
	if u == nil || key == "" || db.First(&owner).Error != nil || u.Id != owner.Id {
		c.Status(404)
		return
	}
	now := time.Now().Unix()
	if c.Request.Method == http.MethodPost {
		if !session.ValidateCSRFToken(c) {
			c.Status(403)
			return
		}
		id, err := strconv.ParseInt(c.PostForm("id"), 10, 64)
		var target model.PanelSession
		if err != nil || db.Where("id = ? AND user_id = ? AND epoch = ? AND digest <> ? AND ended = 0 AND expires > ?", id, u.Id, u.LoginEpoch, key, now).First(&target).Error != nil {
			c.Status(409)
			return
		}
		if session.End(u.Id, target.Digest, "بسته‌شده توسط مدیر") != nil {
			c.Status(500)
			return
		}
		c.Redirect(303, c.Request.URL.Path)
		return
	}
	token, err := session.EnsureCSRFToken(c)
	if err != nil {
		c.Status(500)
		return
	}
	var active, history []model.PanelSession
	if db.Where("user_id = ? AND epoch = ? AND ended = 0 AND expires > ?", u.Id, u.LoginEpoch, now).Order("seen DESC").Find(&active).Error != nil ||
		db.Where("user_id = ? AND (epoch <> ? OR ended <> 0 OR expires <= ?)", u.Id, u.LoginEpoch, now).Order("started DESC").Limit(100).Find(&history).Error != nil {
		c.Status(500)
		return
	}
	rows := make([]sessionView, 0, len(active)+len(history))
	for i, r := range append(active, history...) {
		b, o := describe(r.Agent)
		if r.Reason == "" && i >= len(active) {
			r.Reason = "منقضی یا باطل‌شده"
		}
		rows = append(rows, sessionView{r, r.Digest == key, i < len(active), b, o})
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := sessionHTML.Execute(c.Writer, gin.H{"Groups": groupViews(rows), "Count": len(active), "User": u.Username, "Token": token}); err != nil {
		logger.Warning("session page rendering failed")
	}
}
