package service

import (
	"context"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
	"net"
	"strconv"
	"time"
)

func DestinationRates(ctx context.Context, email string) map[string]any {
	unavailable := map[string]any{"state": "unavailable"}
	if light, _ := new(SettingService).GetRelayLightMode(); light {
		return unavailable
	}
	p := currentXrayProcess()
	if p == nil || !p.IsRunning() {
		return unavailable
	}
	var api xray.XrayAPI
	if api.Init(p.GetAPIPort()) != nil {
		return unavailable
	}
	defer api.Close()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	report, err := api.ClientIPControl(ctx, "target-rates", email, "", 0)
	if err != nil {
		return unavailable
	}
	if report["ready"] != true {
		return map[string]any{"state": "warming"}
	}
	rows, _ := report["rows"].(map[string]any)
	services := map[string][2]float64{}
	sites := map[string][2]float64{}
	labels := map[string]string{}
	for addr, v := range rows {
		b, ok := v.([]any)
		if !ok || len(b) != 2 {
			continue
		}
		up, _ := b[0].(float64)
		down, _ := b[1].(float64)
		proto, h, port := splitDestination(addr)
		if h == "" {
			continue
		}
		domain, ip := "", ""
		if parsed := net.ParseIP(h); parsed != nil {
			ip = parsed.String()
			h = ip
		} else {
			domain = compactDomain(h)
			h = domain
		}
		name, _, _ := classifyDestination(domain, ip)
		key := proto + ":" + h + ":" + strconv.Itoa(port)
		labels[key] = name
		a := services[name]
		services[name] = [2]float64{a[0] + up, a[1] + down}
		a = sites[key]
		sites[key] = [2]float64{a[0] + up, a[1] + down}
	}
	return map[string]any{"state": "ready", "services": services, "labels": labels, "sites": sites, "limited": report["limited"]}
}
