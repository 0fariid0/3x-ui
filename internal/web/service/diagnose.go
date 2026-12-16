package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
	"github.com/xtls/xray-core/app/proxyman/command"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var coreCheck sync.Mutex

func ValidateCore(binary string) error {
	if !coreCheck.TryLock() {
		return errors.New("another Xray validation is running")
	}
	defer coreCheck.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, binary, "run", "-test", "-c", xray.GetConfigPath()).Run()
}
func RouteWarnings() []string {
	raw, err := (&SettingService{}).GetXrayConfigTemplate()
	var c struct {
		Routing struct{ Rules []map[string]any }
	}
	if err != nil || json.Unmarshal([]byte(UnwrapXrayTemplateConfig(raw)), &c) != nil {
		return []string{"خواندن مسیریابی ممکن نشد"}
	}
	return ruleWarnings(c.Routing.Rules)
}
func ruleWarnings(rules []map[string]any) []string {
	out := []string{}
	seen := map[string]int{}
	for i, r := range rules {
		if r["enabled"] == false {
			continue
		}
		for _, k := range []string{"domain", "ip"} {
			values, _ := r[k].([]any)
			for _, v := range values {
				value, ok := v.(string)
				if !ok {
					continue
				}
				key := k + ":" + strings.ToLower(value)
				j, found := seen[key]
				if k == "domain" && (strings.HasPrefix(key, "domain:domain:") || strings.HasPrefix(key, "domain:full:")) {
					host := strings.SplitN(key, ":", 3)[2]
					for host != "" {
						if idx, ok := seen["domain:domain:"+host]; ok && (!found || idx < j) {
							j = idx
							found = true
						}
						_, host, _ = strings.Cut(host, ".")
					}
				}
				if _, exists := seen[key]; !exists {
					seen[key] = i
				}
				if found && j != i {
					first := rules[j]
					if fmt.Sprint(first["outboundTag"]) != fmt.Sprint(r["outboundTag"]) || fmt.Sprint(first["balancerTag"]) != fmt.Sprint(r["balancerTag"]) {
						out = append(out, fmt.Sprintf("قانون %d پیش از %d · %s · هم‌پوشانی مقصد با خروجی متفاوت؛ شرط‌ها را بررسی کنید", j+1, i+1, value))
						if len(out) >= 50 {
							return out
						}
					}
				}
			}
		}
	}
	return out
}

type Diagnostic struct {
	Email, Reason, Source string
	Mismatch              bool
}

func CheckAccounts() (out []Diagnostic, err error) {
	db := database.GetDB()
	var rows []struct {
		Email, Tag, Protocol      string
		Enable, Active            bool
		TotalGB, ExpiryTime, Used int64
		NodeID                    *int
	}
	if err = db.Raw(`SELECT c.email,c.enable,c.total_gb,c.expiry_time,coalesce(t.up+t.down,0) as used,i.tag,i.protocol,i.enable as active,i.node_id FROM clients c JOIN client_inbounds l ON l.client_id=c.id JOIN inbounds i ON i.id=l.inbound_id LEFT JOIN client_traffics t ON t.email=c.email ORDER BY c.email`).Scan(&rows).Error; err != nil {
		return
	}
	p := currentXrayProcess()
	var api xray.XrayAPI
	live := p != nil && p.IsRunning() && api.Init(p.GetAPIPort()) == nil
	if live {
		defer api.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	cache := map[string]map[string]bool{}
	now := time.Now().UnixMilli()
	disabled := map[string]string{}
	var events []model.ClientEvent
	if err = db.Select("email,summary").Where("id IN (?)", db.Model(&model.ClientEvent{}).Select("max(id)").Where("kind=?", "disabled").Group("email")).Find(&events).Error; err != nil {
		return
	}
	for _, ev := range events {
		disabled[ev.Email] = ev.Summary
	}
	bans := map[string][]string{}
	entries, _ := scopedEntries()
	for _, v := range entries {
		if v.Permanent || v.ExpiresAt > now {
			bans[v.Email] = append(bans[v.Email], v.IP)
		}
	}
	for _, r := range rows {
		d := Diagnostic{Email: r.Email, Source: r.Tag}
		switch {
		case r.ExpiryTime > 0 && r.ExpiryTime <= now:
			d.Reason = "تاریخ گذشته"
		case r.TotalGB > 0 && r.Used >= r.TotalGB:
			d.Reason = "اتمام حجم"
		case !r.Enable:
			d.Reason = "غیرفعال"
		case !r.Active:
			d.Reason = "اینباند خاموش"
		}
		if !r.Enable {
			if actor := disabled[r.Email]; actor != "" {
				d.Source += " · آخرین غیرفعال‌سازی: " + actor
			}
		}
		if r.NodeID == nil && r.Active && (r.Protocol == "vless" || r.Protocol == "vmess" || r.Protocol == "trojan" || r.Protocol == "shadowsocks") {
			users, done := cache[r.Tag]
			if !done && live {
				res, e := (*api.HandlerServiceClient).GetInboundUsers(ctx, &command.GetInboundUserRequest{Tag: r.Tag})
				if e == nil {
					users = map[string]bool{}
					for _, u := range res.Users {
						users[u.Email] = true
					}
				}
				cache[r.Tag] = users
			}
			if users == nil {
				d.Source += " · بررسی زنده ناموفق"
				if d.Reason == "" {
					d.Reason = "نامشخص"
				}
			} else if users[r.Email] != (r.Enable && d.Reason == "") {
				d.Mismatch = true
				if users[r.Email] {
					d.Reason += " · هنوز در هسته است"
				} else {
					d.Reason = "در هسته موجود نیست"
				}
			}
		} else if r.Active {
			d.Source += " · بدون بررسی زنده"
			if d.Reason == "" {
				d.Reason = "بررسی نشده"
			}
		}
		if users := cache[r.Tag]; users != nil {
			delete(users, r.Email)
		}
		if ips := bans[r.Email]; r.NodeID == nil && len(ips) > 0 {
			if d.Reason == "" {
				d.Reason = "مسدودی جزئی IP"
			}
			d.Source += " · IP مسدود ثبت‌شده: " + strings.Join(ips, ", ")
		}
		if d.Reason != "" {
			out = append(out, d)
		}
	}
	for tag, users := range cache {
		for email := range users {
			if email != "" {
				out = append(out, Diagnostic{Email: email, Source: tag, Reason: "فقط در هسته", Mismatch: true})
			}
		}
	}
	return out, nil
}
