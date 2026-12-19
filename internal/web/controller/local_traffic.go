package controller

import (
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
)

func (a *ServerController) localTraffic(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	data, err := a.settingService.LocalTraffic(c.Request.Context())
	jsonObj(c, data, err)
}

func (a *ServerController) saveLocalName(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
	var req struct {
		IP   string  `json:"ip"`
		Name *string `json:"name"`
	}
	if c.ShouldBindJSON(&req) != nil || req.Name == nil {
		jsonObj(c, nil, errors.New("invalid local name request"))
		return
	}
	jsonObj(c, nil, a.settingService.SetLocalName(req.IP, *req.Name))
}
