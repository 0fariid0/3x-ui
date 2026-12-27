package service

import (
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
	"os"
	"path/filepath"
	"testing"
)

func TestCandidateIsolation(t *testing.T) {
	binary := os.Getenv("FARA_CORE_BINARY")
	if binary == "" {
		t.Skip("requires Xray")
	}
	dir := t.TempDir()
	t.Setenv("XUI_BIN_FOLDER", dir)
	if err := os.Symlink(binary, xray.GetBinaryPath()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(xray.GetConfigPath(), []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := &xray.Config{OutboundConfigs: []byte(`[{"protocol":"freedom","tag":"direct"}]`)}
	if err := checkCandidate(cfg, "26.12.22"); err != nil {
		t.Fatal(err)
	}
	cfg.OutboundConfigs = []byte(`[{"protocol":"not-real"}]`)
	if checkCandidate(cfg, "26.12.22") == nil {
		t.Fatal("accepted invalid protocol")
	}
	b, _ := os.ReadFile(xray.GetConfigPath())
	matches, _ := filepath.Glob(filepath.Join(dir, ".candidate-*"))
	if string(b) != "original" || len(matches) != 0 {
		t.Fatal("active configuration changed or temporary file retained")
	}
}
