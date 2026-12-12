package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/land-registry/state-service/internal/model"
	"github.com/land-registry/state-service/internal/service"
)

type StateHandler struct {
	svc *service.StateService
}

func NewStateHandler(svc *service.StateService) *StateHandler {
	return &StateHandler{svc: svc}
}

func (h *StateHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"service": "state-service", "status": "healthy"}})
}

func (h *StateHandler) Login(c *gin.Context) {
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

func (h *StateHandler) CreateLand(c *gin.Context) {
	var input model.CreateLandInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	adminID := c.GetString("adminId")
	land, err := h.svc.CreateLand(c.Request.Context(), adminID, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": land, "message": "land created and tokens minted by StateGovMSP"})
}

func (h *StateHandler) ListLands(c *gin.Context) {
	lands, err := h.svc.ListLands(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": lands})
}

func (h *StateHandler) ListTransfers(c *gin.Context) {
	list, err := h.svc.ListTransfers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *StateHandler) ApproveTransfer(c *gin.Context) {
	id := c.Param("id")
	var body model.ReviewDecisionInput
	_ = c.ShouldBindJSON(&body)
	adminID := c.GetString("adminId")
	tr, err := h.svc.ApproveTransfer(c.Request.Context(), id, adminID, body.Remarks)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tr, "message": "approved by State Government and forwarded to Land Operator"})
}

func (h *StateHandler) RejectTransfer(c *gin.Context) {
	id := c.Param("id")
	var body model.ReviewDecisionInput
	_ = c.ShouldBindJSON(&body)
	adminID := c.GetString("adminId")
	tr, err := h.svc.RejectTransfer(c.Request.Context(), id, adminID, body.Remarks)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tr, "message": "rejected by State Government"})
}

func (h *StateHandler) InternalInitiateTransfer(c *gin.Context) {
	var tr model.TransferReview
	if err := c.ShouldBindJSON(&tr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	res, err := h.svc.InitiateTransferFromCustomer(c.Request.Context(), tr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": res})
}

func (h *StateHandler) InternalListLandForSale(c *gin.Context) {
	var req struct {
		LandID        string  `json:"landId" binding:"required"`
		OwnerID       string  `json:"ownerId" binding:"required"`
		TokenAmount   int64   `json:"tokenAmount" binding:"required,gt=0"`
		PricePerToken float64 `json:"pricePerToken" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	if err := h.svc.ListLandForSale(c.Request.Context(), req.LandID, req.OwnerID, req.TokenAmount, req.PricePerToken); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
