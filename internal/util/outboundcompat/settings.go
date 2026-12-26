// Package outboundcompat adapts legacy single-server outbounds for the December core.
// It never writes to the panel's stored configuration.
package outboundcompat

import (
	"encoding/json"
	"fmt"
	"strings"
)

type object = map[string]json.RawMessage

func Normalize(protocol string, settings *json.RawMessage, mux json.RawMessage) (*json.RawMessage, error) {
	kind := strings.ToLower(protocol)
	key := "servers"
	switch kind {
	case "vless", "vmess":
		key = "vnext"
	case "trojan", "socks", "http", "shadowsocks":
	default:
		return settings, nil
	}
	if settings == nil {
		return nil, nil
	}
	var fields object
	if err := json.Unmarshal(*settings, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		return settings, nil
	}
	if nested, ok := fields[key]; ok {
		var entries []object
		if json.Unmarshal(nested, &entries) != nil || len(entries) != 1 || entries[0] == nil {
			return nil, fmt.Errorf("%s: expected one %s entry", kind, key)
		}
		delete(fields, key)
		for k, v := range entries[0] {
			fields[k] = v
		}
		if raw, ok := fields["users"]; ok {
			var users []object
			if json.Unmarshal(raw, &users) != nil || len(users) > 1 || (len(users) == 1 && users[0] == nil) {
				return nil, fmt.Errorf("%s: expected a single outbound user", kind)
			}
			delete(fields, "users")
			if len(users) == 1 {
				for k, v := range users[0] {
					if k != "address" && k != "port" {
						fields[k] = v
					}
				}
			}
		}
	}
	if key == "vnext" && len(mux) > 0 && fields["multiplex"] == nil {
		var old object
		if err := json.Unmarshal(mux, &old); err != nil {
			return nil, err
		}
		if string(old["enabled"]) == "true" {
			mapped := object{}
			for from, to := range map[string]string{"concurrency": "maxInnerConns", "xudpConcurrency": "xudpMaxInnerConns", "xudpProxyUDP443": "xudpProxyUDP443"} {
				if v := old[from]; v != nil {
					mapped[to] = v
				}
			}
			raw, err := json.Marshal(mapped)
			if err != nil {
				return nil, err
			}
			fields["multiplex"] = raw
		}
	}
	result, err := json.Marshal(fields)
	return (*json.RawMessage)(&result), err
}
