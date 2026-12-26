package xray

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// AdaptXDNS upgrades the legacy form only in the runtime copy.
func AdaptXDNS(raw []byte, version string) []byte {
	if !bytes.Contains(raw, []byte("xdns")) {
		return raw
	}
	var y, m, d int
	if n, _ := fmt.Sscanf(strings.TrimPrefix(version, "v"), "%d.%d.%d", &y, &m, &d); n != 3 || y*10000+m*100+d < 261222 {
		return raw
	}
	var root map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if dec.Decode(&root) != nil {
		return raw
	}
	objects := []any{root}
	for _, k := range []string{"inbounds", "outbounds"} {
		a, _ := root[k].([]any)
		objects = append(objects, a...)
	}
	changed := false
	for _, o := range objects {
		obj, _ := o.(map[string]any)
		stream, _ := obj["streamSettings"].(map[string]any)
		mask, _ := stream["finalmask"].(map[string]any)
		udp, _ := mask["udp"].([]any)
		for _, v := range udp {
			entry, _ := v.(map[string]any)
			if entry["type"] != "xdns" {
				continue
			}
			s, _ := entry["settings"].(map[string]any)
			domains, _ := s["domains"].([]any)
			for i, item := range domains {
				if name, ok := item.(string); ok {
					host, kind, has := strings.Cut(name, ":")
					domain := map[string]any{"names": []string{host}}
					if has {
						code, ok := map[string]int{"a": 1, "cname": 5, "txt": 16, "aaaa": 28}[strings.ToLower(kind)]
						if !ok {
							continue
						}
						domain["types"] = []int{code}
					}
					domains[i] = domain
					changed = true
				}
			}
			resolvers, _ := s["resolvers"].([]any)
			for i, item := range resolvers {
				if addr, ok := item.(string); ok {
					if prefix, rest, found := strings.Cut(addr, "+"); found && !strings.Contains(prefix, "://") {
						addr = rest
					}
					resolvers[i] = map[string]any{"addrs": []string{addr}}
					changed = true
				}
			}
		}
	}
	if changed {
		if b, e := json.MarshalIndent(root, "", "  "); e == nil {
			return b
		}
	}
	return raw
}
