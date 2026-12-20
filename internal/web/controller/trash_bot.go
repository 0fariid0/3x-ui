package controller

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v3/internal/web/service"
	"net/http"
)

func (a *ClientController) trashUsage(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	var k service.TrashIdentity
	if c.ShouldBindJSON(&k) != nil {
		jsonObj(c, nil, errors.New("invalid request"))
		return
	}
	data, err := service.TrashUsage(k)
	jsonObj(c, data, err)
}
func (a *ClientController) trashRenew(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	var req service.TrashRenewal
	if c.ShouldBindJSON(&req) != nil {
		jsonObj(c, nil, errors.New("invalid request"))
		return
	}
	if err := a.audited(c).RenewTrash(req); err != nil {
		jsonObj(c, nil, err)
		return
	}
	notifyClientsChanged()
	jsonObj(c, gin.H{"restored": true, "nodePending": a.inboundService.AnyNodePending(req.InboundIDs)}, nil)
}
