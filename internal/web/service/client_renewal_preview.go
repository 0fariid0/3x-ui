package service

import (
	"time"

	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/util/common"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
)

type ClientRenewalPreviewRequest struct {
	Weekday    *int  `json:"weekday"`
	ExpiryTime int64 `json:"expiryTime" example:"1893456000000"`
	Reset      int   `json:"reset" example:"0"`
	ResetDay   int   `json:"resetDay" example:"1"`

	ResetMax   int `json:"resetMax" example:"0"`
	ResetCount int `json:"resetCount" example:"0"`
}

type ClientRenewalPreview struct {
	TimeZone            string `json:"timeZone" example:"UTC"`
	RenewAt             string `json:"renewAt" example:"2030-01-01T00:00:00Z"`
	ValidThrough        string `json:"validThrough" example:"2029-12-31T23:59:59Z"`
	NextExpiry          string `json:"nextExpiry" example:"2030-02-01T00:00:00Z"`
	SuggestedExpiryTime int64  `json:"suggestedExpiryTime" example:"1893456000000"`
	SuggestedExpiry     string `json:"suggestedExpiry" example:"2030-01-01T00:00:00Z"`
	Renewals            int    `json:"renewals" example:"1"`
	CanRenew            bool   `json:"canRenew" example:"true"`
	DelayedStart        bool   `json:"delayedStart" example:"false"`
}

func (s *ClientService) PreviewRenewal(request ClientRenewalPreviewRequest, settings *SettingService) (*ClientRenewalPreview, error) {
	client := model.Client{Reset: request.Reset, ResetDay: request.ResetDay}
	if err := validateClientResetDay(client.ResetDay); err != nil {
		return nil, err
	}
	if err := validateClientResetMax(request.ResetMax); err != nil {
		return nil, err
	}
	if request.ResetCount < 0 || request.Reset < 0 || request.Reset > 365000 || request.ExpiryTime > 253402300799999 {
		return nil, common.NewError("invalid renewal preview range")
	}
	loc, err := settings.GetTimeLocation()
	if err != nil {
		return nil, err
	}
	return previewClientRenewal(request, time.Now().UnixMilli(), loc)
}

func previewClientRenewal(request ClientRenewalPreviewRequest, now int64, loc *time.Location) (*ClientRenewalPreview, error) {
	preview := &ClientRenewalPreview{TimeZone: loc.String(), DelayedStart: request.ExpiryTime < 0}
	if request.Weekday != nil {
		day := *request.Weekday
		if day < 0 || day > 6 {
			return nil, common.NewError("invalid weekday")
		}
		current := time.UnixMilli(now).In(loc)
		delta := (day - int(current.Weekday()) + 7) % 7
		if delta == 0 {
			delta = 7
		}
		preview.SuggestedExpiryTime = time.Date(current.Year(), current.Month(), current.Day()+delta, 0, 0, 0, 0, loc).UnixMilli()
		return preview, nil
	}
	if request.ResetDay > 0 {
		preview.SuggestedExpiryTime = nextCalendarRenewal(time.UnixMilli(now), request.ResetDay, loc).UnixMilli()
		if preview.SuggestedExpiryTime <= now {
			return nil, common.NewError("calendar renewal could not find a future expiry")
		}
		preview.SuggestedExpiry = time.UnixMilli(preview.SuggestedExpiryTime).In(loc).Format(time.RFC3339)
	}
	if request.ExpiryTime <= 0 || (request.Reset <= 0 && request.ResetDay <= 0) {
		return preview, nil
	}
	at := request.ExpiryTime
	preview.RenewAt = time.UnixMilli(at).In(loc).Format(time.RFC3339Nano)
	// Billing alignment does not rewrite the stored exclusive deadline; the
	// preview must not promise an extra second before the first renewal.
	preview.ValidThrough = time.UnixMilli(request.ExpiryTime - 1).In(loc).Format(time.RFC3339)
	traffic := &xray.ClientTraffic{
		ExpiryTime: request.ExpiryTime, Reset: request.Reset, ResetDay: request.ResetDay,
		ResetMax: request.ResetMax, ResetCount: request.ResetCount,
	}
	expiry, renewals := catchUpClientRenewal(traffic, max(now, at+1), loc)
	preview.Renewals = renewals
	preview.CanRenew = renewals > 0 && expiry > max(now, at)
	if renewals > 0 {
		preview.NextExpiry = time.UnixMilli(expiry).In(loc).Format(time.RFC3339Nano)
	}
	return preview, nil
}

func catchUpClientRenewal(traffic *xray.ClientTraffic, now int64, renewLocation *time.Location) (int64, int) {
	if traffic.ExpiryTime <= 0 || traffic.ResetDay <= 0 && (traffic.Reset <= 0 || int64(traffic.Reset) > (1<<63-1)/86400000) {
		return traffic.ExpiryTime, 0
	}
	newExpiryTime := traffic.ExpiryTime
	at := time.UnixMilli(newExpiryTime)
	renewals := 0
	for newExpiryTime < now {
		if traffic.ResetMax > 0 && traffic.ResetCount+renewals >= traffic.ResetMax {
			break
		}
		before := newExpiryTime
		if traffic.ResetDay > 0 {
			at = nextCalendarRenewal(at, traffic.ResetDay, renewLocation)
			newExpiryTime = at.UnixMilli()
		} else {
			newExpiryTime += int64(traffic.Reset) * 86400000
		}
		if newExpiryTime <= before {
			return traffic.ExpiryTime, 0
		}
		renewals++
	}
	return newExpiryTime, renewals
}
