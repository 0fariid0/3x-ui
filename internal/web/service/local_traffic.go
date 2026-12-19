package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
)

const localNamesKey = "localTrafficNames"

var localNamesMu sync.Mutex

func (s *SettingService) localNames() (map[string]string, error) {
	names := map[string]string{}
	row, err := s.getSetting(localNamesKey)
	if database.IsNotFound(err) {
		return names, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(row.Value), &names); err != nil || names == nil {
		return nil, errors.New("invalid local names")
	}
	return names, nil
}

func (s *SettingService) SetLocalName(ip, name string) error {
	a, err := netip.ParseAddr(strings.TrimSpace(ip))
	name = strings.TrimSpace(name)
	if err != nil || a.Zone() != "" || !a.Unmap().IsPrivate() || utf8.RuneCountInString(name) > 64 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return errors.New("invalid private IP or name")
	}
	ip = a.Unmap().String()
	localNamesMu.Lock()
	defer localNamesMu.Unlock()
	names, err := s.localNames()
	if err != nil {
		return err
	}
	if name == "" {
		delete(names, ip)
	} else {
		names[ip] = name
	}
	if len(names) > 512 {
		return errors.New("too many local names")
	}
	raw, err := json.Marshal(names)
	if err != nil {
		return err
	}
	return s.saveSetting(localNamesKey, string(raw))
}

func (s *SettingService) LocalTraffic(ctx context.Context) (map[string]any, error) {
	names, err := s.localNames()
	if err != nil {
		return nil, err
	}
	res := map[string]any{"names": names, "rows": []any{}, "available": false}
	p := currentXrayProcess()
	if p == nil || !p.IsRunning() {
		return res, nil
	}
	var api xray.XrayAPI
	if err := api.Init(p.GetAPIPort()); err != nil {
		return res, nil
	}
	defer api.Close()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	report, err := api.ClientIPControl(ctx, "local-traffic", "", "", 0)
	if err == nil && report["rows"] != nil {
		res["available"] = true
		res["rows"] = report["rows"]
		res["limited"] = report["limited"]
	}
	return res, nil
}
