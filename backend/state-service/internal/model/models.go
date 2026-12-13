package model

import "time"

type StateAdmin struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Department   string    `json:"department"`
	BadgeID      string    `json:"badgeId"`
	CreatedAt    time.Time `json:"createdAt"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type CreateLandInput struct {
	ParcelNumber  string  `json:"parcelNumber" binding:"required"`
	SurveyNumber  string  `json:"surveyNumber" binding:"required"`
	Title         string  `json:"title" binding:"required"`
	Location      string  `json:"location" binding:"required"`
	District      string  `json:"district" binding:"required"`
	State         string  `json:"state" binding:"required"`
	AreaSqFt      float64 `json:"areaSqFt" binding:"required,gt=0"`
	Valuation     float64 `json:"valuation" binding:"required,gt=0"`
	PricePerToken float64 `json:"pricePerToken" binding:"required,gt=0"`
	TotalTokens   int64   `json:"totalTokens" binding:"required,gt=0"`
	OwnerID       string  `json:"ownerId" binding:"required"`
	OwnerName     string  `json:"ownerName" binding:"required"`
}

type Land struct {
	LandID          string  `json:"landId"`
	ParcelNumber    string  `json:"parcelNumber"`
	SurveyNumber    string  `json:"surveyNumber"`
	Title           string  `json:"title"`
	Location        string  `json:"location"`
	District        string  `json:"district"`
	State           string  `json:"state"`
	AreaSqFt        float64 `json:"areaSqFt"`
	Valuation       float64 `json:"valuation"`
	PricePerToken   float64 `json:"pricePerToken"`
	TotalTokens     int64   `json:"totalTokens"`
	AvailableTokens int64   `json:"availableTokens"`
	TokenSymbol     string  `json:"tokenSymbol"`
	OwnerID         string  `json:"ownerId"`
	OwnerName       string  `json:"ownerName"`
	Status          string  `json:"status"`
	TxID            string  `json:"txId"`
	CreatedBy       string  `json:"createdBy"`
}

type TransferReview struct {
	TransferID  string  `json:"transferId"`
	LandID      string  `json:"landId"`
	FromOwnerID string  `json:"fromOwnerId"`
	ToOwnerID   string  `json:"toOwnerId"`
	ToOwnerName string  `json:"toOwnerName"`
	TokenAmount int64   `json:"tokenAmount"`
	TotalPrice  float64 `json:"totalPrice"`
	RequestType   string  `json:"requestType"`
	Status        string  `json:"status"`
	PaymentID     string  `json:"paymentId"`
	PaymentStatus string  `json:"paymentStatus"`
	ReviewedBy    string  `json:"reviewedBy"`
	Remarks     string  `json:"remarks"`
	TxID        string  `json:"txId"`
}

type ReviewDecisionInput struct {
	Remarks string `json:"remarks"`
}
