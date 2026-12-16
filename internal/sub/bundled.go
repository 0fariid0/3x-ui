package sub

import (
	"embed"
	"errors"
	"html/template"
	"strings"
	"sync"
)

//go:embed themes/*.html
var bundled embed.FS
var themeCache sync.Map

func bundledTheme(name string) (*template.Template, error) {
	if !strings.HasPrefix(name, "neo-") || strings.ContainsAny(name, "/.*?[]") {
		return nil, errors.New("unknown theme")
	}
	if t, ok := themeCache.Load(name); ok {
		return t.(*template.Template), nil
	}
	raw, err := bundled.ReadFile("themes/" + name + ".html")
	if err != nil {
		return nil, err
	}
	t, err := template.New(name).Parse(string(raw))
	if err == nil {
		themeCache.Store(name, t)
	}
	return t, err
}
