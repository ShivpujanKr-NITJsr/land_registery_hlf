package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/land-registry/operator-service/internal/model"
	"github.com/land-registry/operator-service/internal/service"
)

type OperatorHandler struct {
	svc *service.OperatorService
}

func NewOperatorHandler(svc *service.OperatorService) *OperatorHandler {
	return &OperatorHandler{svc: svc}
}

func (h *OperatorHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"service": "operator-service", "status": "healthy"}})
}

func (h *OperatorHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	admin, token, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"admin": admin, "token": token}})
}

func (h *OperatorHandler) ListLands(c *gin.Context) {
	lands, err := h.svc.ListLands(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": lands})
}

func (h *OperatorHandler) ListTransfers(c *gin.Context) {
	list, err := h.svc.ListTransfers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *OperatorHandler) ExecuteTransfer(c *gin.Context) {
	id := c.Param("id")
	var body model.DecisionInput
	_ = c.ShouldBindJSON(&body)
	adminID := c.GetString("adminId")
	tr, err := h.svc.VerifyAndExecuteTransfer(c.Request.Context(), id, adminID, body.Remarks)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tr, "message": "tokens transferred and committed on both org peers"})
}

func (h *OperatorHandler) RejectTransfer(c *gin.Context) {
	id := c.Param("id")
	var body model.DecisionInput
	_ = c.ShouldBindJSON(&body)
	adminID := c.GetString("adminId")
	tr, err := h.svc.RejectTransfer(c.Request.Context(), id, adminID, body.Remarks)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tr})
}

func (h *OperatorHandler) VerifyLandRecord(c *gin.Context) {
	landID := c.Param("id")
	var body model.DecisionInput
	_ = c.ShouldBindJSON(&body)
	adminID := c.GetString("adminId")
	res, err := h.svc.VerifyLandRecord(c.Request.Context(), landID, adminID, body.Remarks)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": res})
}

func (h *OperatorHandler) AttemptCreateLand(c *gin.Context) {
	err := h.svc.AttemptCreateLand(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *OperatorHandler) ListLedgerEvents(c *gin.Context) {
	events, err := h.svc.ListLedgerEvents(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": events})
}

func (h *OperatorHandler) InternalReceiveStateApproved(c *gin.Context) {
	var tr model.OperatorTransferItem
	if err := c.ShouldBindJSON(&tr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	if err := h.svc.ReceiveStateApprovedTransfer(c.Request.Context(), tr); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true})
}
