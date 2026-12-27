package sub

import (
	"encoding/base64"
	"testing"
)

func TestCustomSubscriptionProfile(t *testing.T) {
	for _, prefix := range []string{"", "happ://routing/onadd/", "incy://routing/onadd/"} {
		raw := `{"DirectSites":["domain:example.org"],"BlockIp":["geoip:private"],"RouteOrder":"direct-block-proxy"}`
		if prefix != "" {
			raw = prefix + base64.StdEncoding.EncodeToString([]byte(raw))
		}
		svc := NewSubJsonService("", "", "", nil)
		svc.configureProfile(`["9.9.9.9","1.1.1.1"]`, raw)
		cfg := svc.baseConfigForRequest(nil)
		rules := cfg["routing"].(map[string]any)["rules"].([]any)
		if len(rules) != 3 || rules[0].(map[string]any)["outboundTag"] != "direct" || rules[1].(map[string]any)["outboundTag"] != "block" {
			t.Fatal(rules)
		}
		if cfg["dns"].(map[string]any)["servers"].([]any)[0] != "9.9.9.9" {
			t.Fatal("DNS override lost")
		}
	}
}
