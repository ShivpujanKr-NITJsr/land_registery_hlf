package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/land-registry/payment-service/internal/model"
	"github.com/land-registry/payment-service/internal/provider"
)

type PaymentHandler struct {
	prov provider.PaymentProvider
}

func NewPaymentHandler(prov provider.PaymentProvider) *PaymentHandler {
	return &PaymentHandler{prov: prov}
}

func (h *PaymentHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{
		"service":  "payment-service",
		"provider": h.prov.Name(),
		"status":   "healthy",
	}})
}

func (h *PaymentHandler) GetWallet(c *gin.Context) {
	ownerID := c.Param("ownerId")
	w, err := h.prov.GetWallet(c.Request.Context(), ownerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": w})
}

func (h *PaymentHandler) Deposit(c *gin.Context) {
	var req model.DepositWithdrawInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	w, tx, err := h.prov.Deposit(c.Request.Context(), req.OwnerID, req.OwnerName, req.Amount, req.Remarks)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"wallet": w, "transaction": tx}})
}

func (h *PaymentHandler) Withdraw(c *gin.Context) {
	var req model.DepositWithdrawInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	w, tx, err := h.prov.Withdraw(c.Request.Context(), req.OwnerID, req.Amount, req.Remarks)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"wallet": w, "transaction": tx}})
}

func (h *PaymentHandler) ListTransactions(c *gin.Context) {
	ownerID := c.Param("ownerId")
	list, err := h.prov.ListTransactions(c.Request.Context(), ownerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *PaymentHandler) HoldEscrow(c *gin.Context) {
	var req model.EscrowHoldInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	tx, err := h.prov.HoldEscrow(c.Request.Context(), req.TransferID, req.BuyerID, req.SellerID, req.Amount, req.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": tx})
}

func (h *PaymentHandler) ReleaseEscrow(c *gin.Context) {
	var req model.EscrowSettleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	tx, err := h.prov.ReleaseEscrow(c.Request.Context(), req.TransferID, req.Remarks)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tx})
}

func (h *PaymentHandler) RefundEscrow(c *gin.Context) {
	var req model.EscrowSettleInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	tx, err := h.prov.RefundEscrow(c.Request.Context(), req.TransferID, req.Remarks)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tx})
}
