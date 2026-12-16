package service

import "testing"

func TestRouteOverlapHints(t *testing.T) {
	rules := []map[string]any{
		{"domain": []any{"domain:example.org"}, "outboundTag": "direct"},
		{"domain": []any{"full:www.example.org", "full:notexample.org"}, "outboundTag": "tunnel"},
		{"domain": []any{"full:example.org"}, "outboundTag": "direct"},
		{"domain": []any{"full:example.org"}, "outboundTag": "blocked", "enabled": false},
	}
	if warnings := ruleWarnings(rules); len(warnings) != 1 {
		t.Fatal(warnings)
	}
}
