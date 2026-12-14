package controller

import (
	"fmt"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestPrivateSessionRevoke(t *testing.T) {
	e, _ := newAPIAuthTestEngine(t)
	e.GET("/secret", privateSessions)
	e.POST("/secret", privateSessions)
	request := func(path string, cookie *http.Cookie, form url.Values) *httptest.ResponseRecorder {
		method := "GET"
		if form != nil {
			method = "POST"
		}
		r := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("User-Agent", "Chrome/118 <script>alert(1)</script>")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		e.ServeHTTP(w, r)
		return w
	}
	if request("/secret", nil, nil).Code != 404 {
		t.Fatal("guest access")
	}
	a := request("/test-login", nil, nil).Result().Cookies()[0]
	b := request("/test-login", nil, nil).Result().Cookies()[0]
	page := request("/secret", a, nil)
	a = page.Result().Cookies()[0]
	var last model.PanelSession
	database.GetDB().Last(&last)
	if strings.Contains(page.Body.String(), last.Digest) || strings.Contains(page.Body.String(), "<script>") {
		t.Fatal("data exposure")
	}
	tok := regexp.MustCompile(`name="_csrf" value="([^"]+)"`).FindStringSubmatch(page.Body.String())
	if len(tok) != 2 {
		t.Fatal("missing form")
	}
	f := url.Values{"id": {fmt.Sprint(last.ID)}}
	if request("/secret", a, f).Code != 403 {
		t.Fatal("csrf")
	}
	f.Set("_csrf", tok[1])
	if request("/secret", a, f).Code != 303 {
		t.Fatal("revoke")
	}
	if request("/secret", b, nil).Code != 404 || request("/secret", a, nil).Code != 200 {
		t.Fatal("bad session isolation")
	}
}

func TestGroupBotSessions(t *testing.T) {
	var rows []sessionView
	for _, label := range []string{"sales", "sales", "support"} {
		rows = append(rows, sessionView{PanelSession: model.PanelSession{IP: "192.0.2.1", BotLabel: label, Agent: "curl/8"}, Active: true})
	}
	groups := groupViews(rows)
	if len(groups) != 3 || len(groups[1].Rows) != 2 || len(groups[2].Rows) != 1 {
		t.Fatal("bot sessions not separated")
	}
}
