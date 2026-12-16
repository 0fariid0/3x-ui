package sub

import (
	"bytes"
	"strings"
	"testing"
)

func TestBundledThemes(t *testing.T) {
	files, _ := bundled.ReadDir("themes")
	if len(files) != 10 {
		t.Fatal(len(files))
	}
	for _, f := range files {
		name := strings.TrimSuffix(f.Name(), ".html")
		tmpl, e := bundledTheme(name)
		if e != nil {
			t.Error(e)
			continue
		}
		var buf bytes.Buffer
		e = tmpl.Execute(&buf, map[string]any{"isOnline": true, "lastOnline": int64(1700000000000), "links": []string{"vless://test"}, "emails": []string{"test"}, "enabled": true})
		if e != nil {
			t.Error(name, e)
		}
		if name == "neo-smart-usage" && !strings.Contains(buf.String(), "window.neoLive=") {
			t.Error("missing status")
		}
	}
}
