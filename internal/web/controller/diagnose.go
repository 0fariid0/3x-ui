package controller

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/web/service"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
	"time"
)

func diagnose(c *gin.Context) {
	switch c.Param("action") {
	case "trash":
		var rows []model.ClientTrash
		err := database.GetDB().Select("id,email,until").Where("until>?", time.Now().UnixMilli()).Order("id desc").Find(&rows).Error
		jsonObj(c, rows, err)
	case "restore":
		var req struct{ ID int64 }
		if c.ShouldBindJSON(&req) != nil || req.ID <= 0 {
			jsonObj(c, nil, errors.New("شناسه نامعتبر"))
			return
		}
		err := service.RestoreDeleted(req.ID)
		if err == nil {
			notifyClientsChanged()
		}
		jsonObj(c, true, err)
	case "accounts":
		rows, err := service.CheckAccounts()
		jsonObj(c, rows, err)
	case "sync":
		err := (&service.XrayService{}).RestartXray(true)
		jsonObj(c, true, err)
	case "routes":
		jsonObj(c, service.RouteWarnings(), nil)
	case "check":
		jsonObj(c, true, service.ValidateCore(xray.GetBinaryPath()))
	case "incident":
		jsonObj(c, xray.RecentIncidents(), nil)
	default:
		c.Status(404)
	}
}
