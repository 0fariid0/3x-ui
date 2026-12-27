package service

import (
	"encoding/json"
	"strings"

	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/util/common"
)

// inboundFlowOverrides returns each linked inbound's flow_override: the reliable
// per-inbound flow, unlike clients.flow (see EffectiveFlow).
func inboundFlowOverrides(recordId int) (map[int]string, error) {
	var links []model.ClientInbound
	if err := database.GetDB().Select("inbound_id", "flow_override").
		Where("client_id = ?", recordId).Find(&links).Error; err != nil {
		return nil, err
	}
	flows := make(map[int]string, len(links))
	for _, link := range links {
		flows[link.InboundId] = link.FlowOverride
	}
	return flows, nil
}

// ApplyClientPatch works on the previous account. A field absent from the JSON
// request must not be reset just because the bot did not send the whole form.
func (s *ClientService) ApplyClientPatch(ib *InboundService, prev *model.ClientRecord, body []byte, filter ...int) (model.Client, bool, error) {
	var empty model.Client
	if prev == nil {
		return empty, false, common.NewError("client not found")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return empty, false, err
	}
	if len(fields) == 0 {
		return empty, false, common.NewError("empty update")
	}
	has := func(k string) bool {
		for name := range fields {
			if strings.EqualFold(name, k) {
				return true
			}
		}
		return false
	}
	req := struct {
		model.Client
		LimitHwid int `json:"limitHwid"`
	}{*prev.ToClient(), prev.LimitHwid}
	if has("reverse") {
		req.Reverse = nil
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return empty, false, err
	}
	if !has("enable") && !req.Enable && (req.TotalGB != prev.TotalGB || req.ExpiryTime != prev.ExpiryTime) && s.renewalReenables(prev.Email, req.TotalGB, req.ExpiryTime) {
		req.Enable = true
	}
	var flows map[int]string
	if !has("flow") {
		var err error
		flows, err = inboundFlowOverrides(prev.Id)
		if err != nil {
			return empty, false, err
		}
	}
	restart, err := s.updateWithFlows(ib, prev.Id, req.Client, req.LimitHwid, flows, filter...)
	return req.Client, restart, err
}
