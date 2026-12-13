package handler

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
	"github.com/land-registry/customer-service/internal/model"
	"github.com/land-registry/customer-service/internal/service"
	"github.com/land-registry/customer-service/pkg/response"
)

type CustomerHandler struct {
	svc *service.CustomerService
}

func NewCustomerHandler(svc *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{svc: svc}
}

func (h *CustomerHandler) Health(c *gin.Context) {
	response.OK(c, gin.H{"service": "customer-service", "status": "healthy"}, "ok")
}

func (h *CustomerHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	customer, token, err := h.svc.Register(c.Request.Context(), req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, gin.H{"customer": customer, "token": token}, "customer registered")
}

func (h *CustomerHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	customer, token, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}
	response.OK(c, gin.H{"customer": customer, "token": token}, "login successful")
}

func (h *CustomerHandler) ListCustomers(c *gin.Context) {
	customers, err := h.svc.ListCustomers(c.Request.Context())
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, customers, "customers fetched")
}

func (h *CustomerHandler) GetLands(c *gin.Context) {
	lands, source, err := h.svc.GetLands(c.Request.Context())
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, gin.H{"lands": lands, "source": source}, "lands fetched")
}

func (h *CustomerHandler) GetMyTokens(c *gin.Context) {
	userID := c.GetString("userId")
	tokens, source, err := h.svc.GetMyTokens(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, gin.H{"tokens": tokens, "source": source}, "tokens fetched")
}

func (h *CustomerHandler) InitiateTransfer(c *gin.Context) {
	var input model.InitiateTransferInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID := c.GetString("userId")
	userName := c.GetString("name")
	tr, err := h.svc.InitiateTransfer(c.Request.Context(), userID, userName, input)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, tr, "transfer initiated and forwarded to State Government")
}

func (h *CustomerHandler) ListLandForSale(c *gin.Context) {
	landID := c.Param("id")
	var input model.ListLandInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID := c.GetString("userId")
	if err := h.svc.ListLandForSale(c.Request.Context(), userID, landID, input); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"landId": landID}, "land tokens listed for sale")
}

func (h *CustomerHandler) GetMyTransfers(c *gin.Context) {
	userID := c.GetString("userId")
	list, err := h.svc.GetMyTransfers(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, list, "transfers fetched")
}

func (h *CustomerHandler) GetWallet(c *gin.Context) {
	userID := c.GetString("userId")
	data, err := h.svc.GetWallet(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, data, "wallet fetched")
}

func (h *CustomerHandler) GetWalletTransactions(c *gin.Context) {
	userID := c.GetString("userId")
	data, err := h.svc.GetWalletTransactions(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, data, "wallet transactions fetched")
}

func (h *CustomerHandler) DepositWallet(c *gin.Context) {
	var input model.WalletAmountInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID := c.GetString("userId")
	userName := c.GetString("name")
	data, err := h.svc.DepositWallet(c.Request.Context(), userID, userName, input.Amount, input.Remarks)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, data, "mock funds deposited")
}

func (h *CustomerHandler) WithdrawWallet(c *gin.Context) {
	var input model.WalletAmountInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID := c.GetString("userId")
	data, err := h.svc.WithdrawWallet(c.Request.Context(), userID, input.Amount, input.Remarks)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, data, "funds withdrawn to mock bank")
}

func (h *CustomerHandler) SyncEvent(c *gin.Context) {
	var req struct {
		EventType string          `json:"eventType" binding:"required"`
		Payload   json.RawMessage `json:"payload" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.SyncFromInternalEvent(c.Request.Context(), req.EventType, req.Payload); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, nil, "synced")
}
