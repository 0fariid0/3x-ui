package outboundcompat

import (
	"encoding/json"
	"testing"
)

func TestNormalize(t *testing.T) {
	for _, proto := range []string{"vless", "vmess", "shadowsocks", "trojan", "socks", "http"} {
		key := "servers"
		if proto == "vless" || proto == "vmess" {
			key = "vnext"
		}
		raw := json.RawMessage(`{"` + key + `":[{"address":"example.org","port":443,"users":[{"email":"client"}]}]}`)
		got, err := Normalize(proto, &raw, json.RawMessage(`{"enabled":true,"concurrency":4}`))
		if err != nil {
			t.Fatal(err)
		}
		var out struct {
			Address, Email string
			Port           int
			Multiplex      struct{ MaxInnerConns int }
		}
		if json.Unmarshal(*got, &out) != nil || out.Address != "example.org" || out.Email != "client" || out.Port != 443 || (key == "vnext" && out.Multiplex.MaxInnerConns != 4) {
			t.Fatalf("%s: %s", proto, *got)
		}
	}
	multi := json.RawMessage(`{"servers":[{},{}]}`)
	if _, err := Normalize("socks", &multi, nil); err == nil {
		t.Fatal("silently discarded second server")
	}
}
