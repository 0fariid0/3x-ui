package controller

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/mhsanaei/3x-ui/v3/internal/web/session"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/web/service"
	"github.com/mhsanaei/3x-ui/v3/internal/web/websocket"

	"github.com/gin-gonic/gin"
)

func notifyClientsChanged() {
	websocket.BroadcastInvalidate(websocket.MessageTypeClients)
}

func recordClientEvents(insights *service.ClientInsightService, emails []string, kind, summary string, details any) {
	for _, email := range emails {
		_ = insights.RecordEvent(email, kind, summary, details)
	}
}

func parseInboundIdsQuery(raw string) []int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	ids := make([]int, 0, len(parts))
	for _, p := range parts {
		if id, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

type ClientController struct {
	clientService  service.ClientService
	inboundService service.InboundService
	xrayService    service.XrayService
	settingService service.SettingService
	insightService service.ClientInsightService
}

func NewClientController(g *gin.RouterGroup) *ClientController {
	a := &ClientController{}
	a.initRouter(g)
	return a
}

func (a *ClientController) initRouter(g *gin.RouterGroup) {
	g.GET("/list", a.list)
	g.GET("/list/paged", a.listPaged)
	g.GET("/get/:email", a.get)
	g.GET("/get/subId/:subId", a.getBySubId)
	g.POST("/renewalPreview", a.previewRenewal)
	g.GET("/userSuggestions", func(c *gin.Context) {
		res, err := a.clientService.ListUserSuggestions(c.Request.Context(), c.Query("search"))
		jsonObj(c, res, err)
	})
	g.GET("/unattachedAudit", func(c *gin.Context) {
		res, err := a.clientService.Unattached(c.Request.Context())
		jsonObj(c, res, err)
	})
	g.GET("/get/tgId/:tgId", a.getByTgId)
	g.GET("/traffic/:email", a.getTrafficByEmail)
	g.GET("/subLinks/:subId", a.getSubLinks)
	g.GET("/links/:email", a.getClientLinks)
	g.GET("/subscriptionApps/:email", a.getSubscriptionApps)
	g.GET("/subscriptionLinkOptions/:email", a.getSubscriptionLinkOptions)
	g.GET("/report/:email", a.getReport)
	g.GET("/destinationRates/:email", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		rec, err := a.clientService.GetRecordByEmail(nil, c.Param("email"))
		if err != nil || rec == nil || !rec.DestinationTracking {
			jsonObj(c, gin.H{"state": "off"}, nil)
			return
		}
		jsonObj(c, service.DestinationRates(c.Request.Context(), rec.Email), nil)
	})
	g.GET("/usageAlerts", a.getUsageAlerts)

	g.GET("/trash/status", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		paused, resumed, err := service.TrashStatus()
		jsonObj(c, gin.H{"purgePaused": paused, "retentionDays": 7, "resumedAt": resumed}, err)
	})
	g.POST("/trash/usage", a.trashUsage)
	g.POST("/trash/renew", a.trashRenew)
	g.POST("/add", a.create)
	g.POST("/update/:email", a.update)
	g.POST("/pin/:email", a.pin)
	g.POST("/del/:email", a.delete)
	g.POST("/:email/attach", a.attach)
	g.POST("/:email/detach", a.detach)
	g.POST("/:email/externalLinks", a.setExternalLinks)
	g.POST("/:email/subscriptionLinkOptions", a.setSubscriptionLinkOptions)
	g.GET("/export", a.export)
	g.POST("/import", a.importClients)
	g.POST("/delOrphans", a.delOrphans)
	g.POST("/resetAllTraffics", a.resetAllTraffics)
	g.POST("/delDepleted", a.delDepleted)
	g.POST("/bulkAdjust", a.bulkAdjust)
	g.GET("/trafficGifts", a.giftList)
	g.POST("/trafficGifts", a.giftApply)
	g.POST("/bulkEnable", a.bulkEnable)
	g.POST("/bulkDisable", a.bulkDisable)
	g.POST("/bulkDel", a.bulkDelete)
	g.POST("/bulkCreate", a.bulkCreate)
	g.GET("/bulkJob", a.bulkJob)
	g.POST("/bulkAttach", a.bulkAttach)
	g.POST("/bulkDetach", a.bulkDetach)
	g.POST("/bulkResetTraffic", a.bulkResetTraffic)
	g.POST("/resetTraffic/:email", a.resetTrafficByEmail)
	g.POST("/updateTraffic/:email", a.updateTrafficByEmail)
	g.POST("/clearDestinations/:email", a.clearDestinations)
	g.POST("/ips/:email", a.getIps)
	g.POST("/clearIps/:email", a.clearIps)
	g.POST("/hwids/:email", a.getHwids)
	g.DELETE("/hwids/:email", a.clearHwids)
	g.DELETE("/hwids/:email/:id", a.deleteHwid)
	g.POST("/onlines", a.onlines)
	g.POST("/onlinesByGuid", a.onlinesByGuid)
	g.POST("/onlineInboundsByGuid", a.onlineInboundsByGuid)
	g.POST("/clientIpsByGuid", a.clientIpsByGuid)
	g.POST("/activeInbounds", a.activeInbounds)
	g.POST("/lastOnline", a.lastOnline)
}

type pinClientRequest struct {
	Pinned bool `json:"pinned"`
}

func (a *ClientController) pin(c *gin.Context) {
	email := c.Param("email")
	var req pinClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	if err := a.clientService.SetPinned(email, req.Pinned); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, gin.H{"email": email, "pinned": req.Pinned}, nil)
	notifyClientsChanged()
}

func (a *ClientController) list(c *gin.Context) {
	rows, err := a.clientService.List()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, rows, nil)
}

func (a *ClientController) listPaged(c *gin.Context) {
	var params service.ClientPageParams
	if err := c.ShouldBindQuery(&params); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	resp, err := a.clientService.ListPaged(&a.inboundService, &a.settingService, params)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, resp, nil)
}

func (a *ClientController) buildClientPayload(rec *model.ClientRecord) (gin.H, error) {
	inboundIds, err := a.clientService.GetInboundIdsForRecord(rec.Id)
	if err != nil {
		return nil, err
	}
	externalLinks, err := a.clientService.GetExternalLinksForRecord(rec.Id)
	if err != nil {
		return nil, err
	}
	flow, err := a.clientService.EffectiveFlow(nil, rec.Id)
	if err != nil {
		return nil, err
	}
	rec.Flow = flow
	var usedTraffic int64
	if t, tErr := a.inboundService.GetClientTrafficByEmail(rec.Email); tErr == nil && t != nil {
		usedTraffic = t.Up + t.Down
	}
	return gin.H{
		"client":        rec,
		"inboundIds":    inboundIds,
		"externalLinks": externalLinks,
		"usedTraffic":   usedTraffic,
	}, nil
}

func (a *ClientController) get(c *gin.Context) {
	email := c.Param("email")
	rec, err := a.clientService.GetRecordByEmail(nil, email)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	payload, err := a.buildClientPayload(rec)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, payload, nil)
}

func (a *ClientController) getByTgId(c *gin.Context) {
	tgIdStr := c.Param("tgId")
	tgId, err := strconv.ParseInt(tgIdStr, 10, 64)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	records, err := a.clientService.GetRecordsByTgID(tgId)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	results := make([]gin.H, 0, len(records))
	for _, rec := range records {
		payload, err := a.buildClientPayload(rec)
		if err != nil {
			jsonMsg(c, I18nWeb(c, "get"), err)
			return
		}
		results = append(results, payload)
	}
	jsonObj(c, results, nil)
}

func (a *ClientController) getReport(c *gin.Context) {
	daysValue, hasDays := c.GetQuery("days")
	hoursValue, hasHours := c.GetQuery("hours")
	if !hasDays && !hasHours {
		daysValue = "1"
		hoursValue = "24"
	} else if !hasDays {
		daysValue = "1"
	} else if !hasHours {
		hoursValue = "0"
	}
	days, _ := strconv.Atoi(daysValue)
	hours, _ := strconv.Atoi(hoursValue)
	report, err := a.insightService.GetReportForRange(c.Param("email"), days, hours)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, report, nil)
}

func (a *ClientController) getUsageAlerts(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "8"))
	alerts, err := a.insightService.GetUsageAlerts(days, limit)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, alerts, nil)
}

func (a *ClientController) clearDestinations(c *gin.Context) {
	email := strings.TrimSpace(c.Param("email"))
	if err := a.insightService.ClearDestinations(email); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.clients.destinationResetFailed"), err)
		return
	}
	_ = a.insightService.RecordEvent(email, "destinations_reset", "Destination history reset", nil)
	jsonMsg(c, I18nWeb(c, "pages.clients.destinationResetSuccess"), nil)
}

func (a *ClientController) create(c *gin.Context) {
	var payload service.ClientCreatePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	needRestart, err := a.clientService.Create(&a.inboundService, &payload)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsgObj(c, I18nWeb(c, "pages.inbounds.toasts.inboundClientAddSuccess"), pendingNodeObj(a.inboundService.AnyNodePending(payload.InboundIds)), nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	_ = a.insightService.RecordEvent(payload.Client.Email, "created", "Client created", map[string]any{"source": requestSource(c), "inboundIds": payload.InboundIds})
	notifyClientsChanged()
}

func (a *ClientController) update(c *gin.Context) {
	email := c.Param("email")
	previous, _ := a.clientService.GetRecordByEmail(nil, email)
	body, err := c.GetRawData()
	if err != nil {
		jsonMsg(c, "", err)
		return
	}
	inboundFilter := parseInboundIdsQuery(c.Query("inboundIds"))
	updated, needRestart, err := a.audited(c).ApplyClientPatch(&a.inboundService, previous, body, inboundFilter...)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsgObj(c, I18nWeb(c, "pages.inbounds.toasts.inboundClientUpdateSuccess"), pendingNodeObj(a.clientService.HasPendingNode(&a.inboundService, email)), nil)
	destinationTrackingChanged := previous != nil && previous.DestinationTracking != updated.DestinationTracking
	if needRestart || destinationTrackingChanged {
		a.xrayService.SetToNeedRestart()
	}
	if updated.Email != email {
		_ = a.insightService.RenameClientHistory(email, updated.Email)
	}
	if previous != nil {
		if after, e := a.clientService.GetRecordByEmail(nil, updated.Email); e == nil && after != nil {
			var fields []string
			add := func(changed bool, name string) {
				if changed {
					fields = append(fields, name)
				}
			}
			add(previous.Email != after.Email, "نام")
			add(previous.UUID != after.UUID || previous.Password != after.Password || previous.Secret != after.Secret || previous.Auth != after.Auth || previous.SubID != after.SubID || previous.PrivateKey != after.PrivateKey || previous.PublicKey != after.PublicKey || previous.PreSharedKey != after.PreSharedKey, "اطلاعات اتصال")
			add(previous.LimitIP != after.LimitIP, "محدودیت IP")
			add(previous.LimitHwid != after.LimitHwid, "محدودیت دستگاه")
			add(previous.Group != after.Group, "گروه")
			add(previous.Flow != after.Flow || previous.Security != after.Security || previous.Reverse != after.Reverse, "پروتکل")
			add(previous.TgID != after.TgID, "تلگرام")
			add(previous.Comment != after.Comment, "توضیحات")
			add(previous.DestinationTracking != after.DestinationTracking, "ثبت مقصد")
			add(previous.Reset != after.Reset || previous.ResetMax != after.ResetMax || previous.ResetDay != after.ResetDay || previous.TrafficReset != after.TrafficReset || previous.TrafficResetDay != after.TrafficResetDay, "تمدید یا بازنشانی")
			if len(fields) > 0 {
				_ = a.insightService.RecordEvent(after.Email, "client_fields", strings.Join(fields, "، "), map[string]any{"source": requestSource(c)})
			}
		}
	}
	notifyClientsChanged()
}

func (a *ClientController) delete(c *gin.Context) {
	email := c.Param("email")
	keepTraffic := c.Query("keepTraffic") == "1"
	needRestart, err := a.clientService.DeleteByEmail(&a.inboundService, email, keepTraffic)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.inboundClientDeleteSuccess"), nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	_ = a.insightService.RecordEvent(email, "deleted", "Client deleted", map[string]any{"keepTraffic": keepTraffic})
	notifyClientsChanged()
}

type attachDetachBody struct {
	InboundIds []int `json:"inboundIds"`
}

type externalLinksBody struct {
	ExternalLinks []service.ExternalLinkInput `json:"externalLinks"`
}

type subscriptionLinkOptionsBody struct {
	DisabledKeys []string `json:"disabledKeys"`
}

func (a *ClientController) attach(c *gin.Context) {
	email := c.Param("email")
	var body attachDetachBody
	if err := c.ShouldBindJSON(&body); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	needRestart, err := a.audited(c).AttachByEmail(&a.inboundService, email, body.InboundIds)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsgObj(c, I18nWeb(c, "pages.inbounds.toasts.inboundClientAddSuccess"), pendingNodeObj(a.inboundService.AnyNodePending(body.InboundIds)), nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	_ = a.insightService.RecordEvent(email, "attached", "Client attached to inbounds", map[string]any{"source": requestSource(c), "inboundIds": body.InboundIds})
	notifyClientsChanged()
}

func (a *ClientController) setExternalLinks(c *gin.Context) {
	email := c.Param("email")
	var body externalLinksBody
	if err := c.ShouldBindJSON(&body); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	if err := a.clientService.SetExternalLinksByEmail(email, body.ExternalLinks); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.inboundClientUpdateSuccess"), nil)
	_ = a.insightService.RecordEvent(email, "external_links", "External subscription links updated", map[string]any{"count": len(body.ExternalLinks)})
	notifyClientsChanged()
}

func (a *ClientController) getSubscriptionApps(c *gin.Context) {
	rows, err := a.clientService.GetSubscriptionAppsByEmail(c.Param("email"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, rows, nil)
}

func (a *ClientController) getSubscriptionLinkOptions(c *gin.Context) {
	rows, err := a.clientService.GetSubscriptionLinkOptionsByEmail(
		c.Param("email"),
		parseInboundIdsQuery(c.Query("inboundIds")),
	)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, rows, nil)
}

func (a *ClientController) setSubscriptionLinkOptions(c *gin.Context) {
	var body subscriptionLinkOptionsBody
	if err := c.ShouldBindJSON(&body); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	if err := a.clientService.SetSubscriptionLinkExclusionsByEmail(c.Param("email"), body.DisabledKeys); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.inboundClientUpdateSuccess"), nil)
	_ = a.insightService.RecordEvent(c.Param("email"), "subscription_links", "Subscription link visibility updated", map[string]any{"disabledKeys": body.DisabledKeys})
	notifyClientsChanged()
}

func (a *ClientController) resetAllTraffics(c *gin.Context) {
	needRestart, err := a.clientService.ResetAllTraffics()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.resetAllClientTrafficSuccess"), nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	notifyClientsChanged()
}

type bulkAdjustRequest struct {
	Emails   []string `json:"emails"`
	AddDays  int      `json:"addDays"`
	AddBytes int64    `json:"addBytes"`
	Flow     string   `json:"flow"`
}

func (a *ClientController) bulkAdjust(c *gin.Context) {
	var req bulkAdjustRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	result, needRestart, err := a.audited(c).BulkAdjust(&a.inboundService, req.Emails, req.AddDays, req.AddBytes, req.Flow)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, result, nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	if req.AddDays == 0 && req.AddBytes == 0 {
		recordClientEvents(&a.insightService, req.Emails, "bulk_adjusted", "Client flow adjusted", req)
	}
	notifyClientsChanged()
}

type bulkDeleteRequest struct {
	Emails      []string `json:"emails"`
	KeepTraffic bool     `json:"keepTraffic"`
}

type bulkAttachRequest struct {
	Async      bool     `json:"async"`
	Emails     []string `json:"emails"`
	InboundIds []int    `json:"inboundIds"`
}

func (a *ClientController) bulkAttach(c *gin.Context) {
	var req bulkAttachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	if req.Async {
		a.queueMembership(c, req.Emails, req.InboundIds, true)
		return
	}
	result, needRestart, err := a.audited(c).BulkAttach(&a.inboundService, req.Emails, req.InboundIds)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, result, nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	recordClientEvents(&a.insightService, req.Emails, "attached", "Client attached to inbounds", map[string]any{"source": requestSource(c), "inboundIds": req.InboundIds})
	notifyClientsChanged()
}

type bulkDetachRequest struct {
	Async      bool     `json:"async"`
	Emails     []string `json:"emails"`
	InboundIds []int    `json:"inboundIds"`
}

func (a *ClientController) bulkDetach(c *gin.Context) {
	var req bulkDetachRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	if req.Async {
		a.queueMembership(c, req.Emails, req.InboundIds, false)
		return
	}
	result, needRestart, err := a.audited(c).BulkDetach(&a.inboundService, req.Emails, req.InboundIds)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, result, nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	recordClientEvents(&a.insightService, req.Emails, "detached", "Client detached from inbounds", map[string]any{"source": requestSource(c), "inboundIds": req.InboundIds})
	notifyClientsChanged()
}

func (a *ClientController) bulkDelete(c *gin.Context) {
	var req bulkDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	result, needRestart, err := a.clientService.BulkDelete(&a.inboundService, req.Emails, req.KeepTraffic)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, result, nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	recordClientEvents(&a.insightService, req.Emails, "deleted", "Client deleted in bulk", map[string]any{"keepTraffic": req.KeepTraffic})
	notifyClientsChanged()
}

type bulkEnableRequest struct {
	Emails []string `json:"emails"`
}

func (a *ClientController) bulkEnable(c *gin.Context) {
	a.bulkSetEnable(c, true)
}

func (a *ClientController) bulkDisable(c *gin.Context) {
	a.bulkSetEnable(c, false)
}

func (a *ClientController) bulkSetEnable(c *gin.Context, enable bool) {
	var req bulkEnableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	result, needRestart, err := a.audited(c).BulkSetEnable(&a.inboundService, req.Emails, enable)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, result, nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}

	notifyClientsChanged()
}

func (a *ClientController) bulkCreate(c *gin.Context) {
	var payloads []service.ClientCreatePayload
	if err := c.ShouldBindJSON(&payloads); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	result, needRestart, err := a.clientService.BulkCreate(&a.inboundService, payloads)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, result, nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	for _, payload := range payloads {
		_ = a.insightService.RecordEvent(payload.Client.Email, "created", "Client created in bulk", map[string]any{"source": requestSource(c), "inboundIds": payload.InboundIds})
	}
	notifyClientsChanged()
}

func (a *ClientController) delDepleted(c *gin.Context) {
	deleted, needRestart, err := a.clientService.DelDepleted(&a.inboundService)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, gin.H{"deleted": deleted}, nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	notifyClientsChanged()
}

// export returns every client as a {client, inboundIds} list in the standard
// envelope. The frontend renders it in a read-only CodeMirror viewer (Copy /
// Download), so this hands back data rather than streaming a file attachment.
func (a *ClientController) export(c *gin.Context) {
	items, err := a.clientService.ExportAll()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, items, nil)
}

type importClientsRequest struct {
	Data string `json:"data"`
}

// importClients accepts the pasted export text as a JSON body { "data": "..." },
// mirroring the inbound import flow. The data string is itself a JSON-encoded
// []ClientCreatePayload, so it is unmarshalled in a second step.
func (a *ClientController) importClients(c *gin.Context) {
	var req importClientsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	var items []service.ClientCreatePayload
	if err := json.Unmarshal([]byte(req.Data), &items); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	result, needRestart, err := a.clientService.ImportClients(&a.inboundService, items)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, result, nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	notifyClientsChanged()
}

func (a *ClientController) delOrphans(c *gin.Context) {
	deleted, err := a.clientService.DeleteOrphans()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, gin.H{"deleted": deleted}, nil)
	notifyClientsChanged()
}

func (a *ClientController) resetTrafficByEmail(c *gin.Context) {
	email := c.Param("email")
	needRestart, err := a.audited(c).ResetTrafficByEmail(&a.inboundService, email)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.resetInboundClientTrafficSuccess"), nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	notifyClientsChanged()
}

type trafficUpdateRequest struct {
	Upload   int64 `json:"upload"`
	Download int64 `json:"download"`
}

func (a *ClientController) updateTrafficByEmail(c *gin.Context) {
	email := c.Param("email")
	var req trafficUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	if err := a.inboundService.UpdateClientTrafficByEmail(email, req.Upload, req.Download); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.inboundClientUpdateSuccess"), nil)
	notifyClientsChanged()
}

func (a *ClientController) getIps(c *gin.Context) {
	email := c.Param("email")
	infos, err := a.inboundService.GetClientIpsWithNodes(email)
	jsonObj(c, infos, err)
}

func (a *ClientController) clientIpsByGuid(c *gin.Context) {
	data, err := a.inboundService.GetClientIpsByGuid()
	jsonObj(c, data, err)
}

func (a *ClientController) clearIps(c *gin.Context) {
	email := c.Param("email")
	if err := a.inboundService.ClearClientIps(email); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.updateSuccess"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.logCleanSuccess"), nil)
	_ = a.insightService.RecordEvent(email, "ip_history_cleared", "Live IP log cleared", nil)
}

func (a *ClientController) getHwids(c *gin.Context) {
	if c.Query("details") == "1" {
		info, err := a.clientService.HwidDetails(c.Param("email"))
		jsonObj(c, info, err)
		return
	}
	infos, err := a.clientService.ListClientHwids(c.Param("email"))
	jsonObj(c, infos, err)
}

func (a *ClientController) clearHwids(c *gin.Context) {
	if err := a.clientService.ClearClientHwids(c.Param("email")); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.updateSuccess"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.logCleanSuccess"), nil)
}

func (a *ClientController) deleteHwid(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	if err := a.clientService.DeleteClientHwid(c.Param("email"), id); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsg(c, I18nWeb(c, "pages.clients.hwidDeleted"), nil)
}

func (a *ClientController) onlines(c *gin.Context) {
	jsonObj(c, a.inboundService.GetOnlineClients(), nil)
}

func (a *ClientController) onlinesByGuid(c *gin.Context) {
	jsonObj(c, a.inboundService.GetOnlineClientsByGuid(), nil)
}

func (a *ClientController) onlineInboundsByGuid(c *gin.Context) {
	jsonObj(c, a.inboundService.GetOnlineInboundsByGuid(), nil)
}

func (a *ClientController) activeInbounds(c *gin.Context) {
	jsonObj(c, a.inboundService.GetActiveInboundsByGuid(), nil)
}

func (a *ClientController) lastOnline(c *gin.Context) {
	data, err := a.inboundService.GetClientsLastOnline()
	jsonObj(c, data, err)
}

func (a *ClientController) getTrafficByEmail(c *gin.Context) {
	email := c.Param("email")
	traffic, err := a.inboundService.GetClientTrafficByEmail(email)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.trafficGetError"), err)
		return
	}
	jsonObj(c, traffic, nil)
}

func (a *ClientController) getSubLinks(c *gin.Context) {
	links, err := a.inboundService.GetSubLinks(resolveHost(c), c.Param("subId"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, links, nil)
}

func (a *ClientController) getClientLinks(c *gin.Context) {
	links, err := a.inboundService.GetAllClientLinks(resolveHost(c), c.Param("email"))
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	jsonObj(c, links, nil)
}

func (a *ClientController) detach(c *gin.Context) {
	email := c.Param("email")
	var body attachDetachBody
	if err := c.ShouldBindJSON(&body); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	needRestart, err := a.audited(c).DetachByEmailMany(&a.inboundService, email, body.InboundIds)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonMsgObj(c, I18nWeb(c, "pages.inbounds.toasts.inboundClientDeleteSuccess"), pendingNodeObj(a.inboundService.AnyNodePending(body.InboundIds)), nil)
	if needRestart {
		a.xrayService.SetToNeedRestart()
	}
	_ = a.insightService.RecordEvent(email, "detached", "Client detached from inbounds", map[string]any{"source": requestSource(c), "inboundIds": body.InboundIds})
	notifyClientsChanged()
}

type bulkResetRequest struct {
	Emails []string `json:"emails"`
}

func (a *ClientController) bulkResetTraffic(c *gin.Context) {
	var req bulkResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	affected, err := a.audited(c).BulkResetTraffic(&a.inboundService, req.Emails)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	jsonObj(c, gin.H{"affected": affected}, nil)
	a.xrayService.SetToNeedRestart()
	notifyClientsChanged()
}

func (a *ClientController) audited(c *gin.Context) *service.ClientService {
	return a.clientService.WithAudit(requestSource(c))
}
func requestSource(c *gin.Context) string {
	u := session.GetLoginUser(c)
	source := "API · " + c.GetString("apiTokenName")
	if !c.GetBool("api_authed") {
		source = "نشست #" + strconv.Itoa(c.GetInt("panelSessionID"))
	}
	if name := c.GetString("panelBot"); name != "" {
		source += " · ربات (نام اعلامی): " + name
	}
	if u != nil {
		source += " · " + u.Username
	}
	browser, osName := describe(c.Request.UserAgent())
	return fmt.Sprintf("%.220s · %s · %.60s / %s · %s", source, getRemoteIp(c), browser, osName, c.FullPath())
}

func (a *ClientController) giftList(c *gin.Context) {
	data, err := service.GiftOptions()
	jsonObj(c, data, err)
}
func (a *ClientController) giftApply(c *gin.Context) {
	var request service.GiftRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		jsonMsg(c, I18nWeb(c, "somethingWentWrong"), err)
		return
	}
	result, err := a.audited(c).ApplyGift(request)
	jsonObj(c, result, err)
	if err == nil {
		notifyClientsChanged()
	}
}

func (a *ClientController) getBySubId(c *gin.Context) {
	records, err := a.clientService.GetRecordsBySubID(c.Param("subId"))
	if err == nil && len(records) == 0 {
		err = fmt.Errorf("client not found")
	}
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.inbounds.toasts.obtain"), err)
		return
	}
	results := make([]gin.H, 0, len(records))
	for _, rec := range records {
		payload, err := a.buildClientPayload(rec)
		if err != nil {
			jsonMsg(c, I18nWeb(c, "get"), err)
			return
		}
		results = append(results, payload)
	}
	jsonObj(c, results, nil)
}

func (a *ClientController) previewRenewal(c *gin.Context) {
	var request service.ClientRenewalPreviewRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		jsonMsg(c, "", err)
		return
	}
	preview, err := a.clientService.PreviewRenewal(request, &a.settingService)
	jsonObj(c, preview, err)
}

func membershipOwner(c *gin.Context) string {
	name := ""
	if u := session.GetLoginUser(c); u != nil {
		name = u.Username
	}
	return fmt.Sprintf("%t:%d:%q:%q", c.GetBool("api_authed"), c.GetInt("panelSessionID"), c.GetString("apiTokenName"), name)
}

type membershipJob struct {
	owner  string
	source string
	result any
	err    error
	done   bool
}

var membershipLock sync.Mutex
var membershipJobs = map[string]*membershipJob{}
var membershipSlot = make(chan struct{}, 1)

func (a *ClientController) bulkJob(c *gin.Context) {
	membershipLock.Lock()
	j := membershipJobs[c.Query("id")]
	if j == nil || j.owner != membershipOwner(c) {
		membershipLock.Unlock()
		jsonObj(c, nil, fmt.Errorf("job unavailable"))
		return
	}
	snapshot := *j
	membershipLock.Unlock()
	if !snapshot.done {
		jsonObj(c, gin.H{"pending": true}, nil)
		return
	}
	jsonObj(c, snapshot.result, snapshot.err)
}
func (a *ClientController) queueMembership(c *gin.Context, emails []string, ids []int, attach bool) {
	select {
	case membershipSlot <- struct{}{}:
	default:
		jsonObj(c, nil, fmt.Errorf("membership update already running"))
		return
	}
	id := rand.Text()
	svc := a.audited(c)
	job := &membershipJob{source: requestSource(c), owner: membershipOwner(c)}
	membershipLock.Lock()
	membershipJobs[id] = job
	membershipLock.Unlock()
	go func() {
		var result any
		var err error
		var restart bool
		defer func() {
			if recover() != nil {
				err = fmt.Errorf("membership update interrupted; check clients before retrying")
			}
			membershipLock.Lock()
			job.result, job.err, job.done = result, err, true
			membershipLock.Unlock()
			<-membershipSlot
			time.AfterFunc(5*time.Minute, func() { membershipLock.Lock(); delete(membershipJobs, id); membershipLock.Unlock() })
		}()
		action, desc := "attached", "Client attached to inbounds"
		if attach {
			result, restart, err = svc.BulkAttach(&a.inboundService, emails, ids)
		} else {
			action, desc = "detached", "Client detached from inbounds"
			result, restart, err = svc.BulkDetach(&a.inboundService, emails, ids)
		}
		if err != nil {
			return
		}
		if restart {
			a.xrayService.SetToNeedRestart()
		}
		recordClientEvents(&a.insightService, emails, action, desc, map[string]any{"source": job.source, "inboundIds": ids})
		notifyClientsChanged()
	}()
	jsonObj(c, gin.H{"jobId": id}, nil)
}
