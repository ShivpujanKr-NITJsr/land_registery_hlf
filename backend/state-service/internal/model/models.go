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

type LandBoundaries struct {
	North string `json:"north"`
	South string `json:"south"`
	East  string `json:"east"`
	West  string `json:"west"`
}

type CurrentOwnerShare struct {
	OwnerID       string  `json:"ownerId"`
	OwnerName     string  `json:"ownerName"`
	Relation      string  `json:"relation"`
	ParentOwnerID string  `json:"parentOwnerId"`
	Tokens        int64   `json:"tokens"`
	SharePercent  float64 `json:"sharePercent"`
	DeedNumber    string  `json:"deedNumber"`
	AcquiredAt    string  `json:"acquiredAt"`
}

type OwnershipHistoryRecord struct {
	OwnerID       string  `json:"ownerId"`
	OwnerName     string  `json:"ownerName"`
	Relation      string  `json:"relation"`
	ParentOwnerID string  `json:"parentOwnerId"`
	TokensHeld    int64   `json:"tokensHeld"`
	SharePercent  float64 `json:"sharePercent"`
	DeedNumber    string  `json:"deedNumber"`
	AcquiredAt    string  `json:"acquiredAt"`
	TransferredAt string  `json:"transferredAt"`
	TxID          string  `json:"txId"`
}

type CreateLandInput struct {
	ParcelNumber      string                   `json:"parcelNumber" binding:"required"`
	SurveyNumber      string                   `json:"surveyNumber" binding:"required"`
	KhataNumber       string                   `json:"khataNumber"`
	KhesraNumber      string                   `json:"khesraNumber"`
	DeedNumber        string                   `json:"deedNumber"`
	RegistryOffice    string                   `json:"registryOffice"`
	LandType          string                   `json:"landType"`
	Title             string                   `json:"title" binding:"required"`
	Location          string                   `json:"location" binding:"required"`
	Circle            string                   `json:"circle"`
	District          string                   `json:"district" binding:"required"`
	State             string                   `json:"state" binding:"required"`
	PinCode           string                   `json:"pinCode"`
	AreaSqFt          float64                  `json:"areaSqFt" binding:"required,gt=0"`
	AreaUnit          string                   `json:"areaUnit"`
	Boundaries        LandBoundaries           `json:"boundaries"`
	EncumbranceStatus string                   `json:"encumbranceStatus"`
	DocumentHash      string                   `json:"documentHash"`
	Valuation         float64                  `json:"valuation" binding:"required,gt=0"`
	PricePerToken     float64                  `json:"pricePerToken" binding:"required,gt=0"`
	TotalTokens       int64                    `json:"totalTokens" binding:"required,gt=0"`
	OwnerID           string                   `json:"ownerId"`
	OwnerName         string                   `json:"ownerName"`
	CurrentOwners     []CurrentOwnerShare      `json:"currentOwners"`
	PreviousOwners    []OwnershipHistoryRecord `json:"previousOwners"`
}

type Land struct {
	LandID            string                   `json:"landId"`
	ParcelNumber      string                   `json:"parcelNumber"`
	SurveyNumber      string                   `json:"surveyNumber"`
	KhataNumber       string                   `json:"khataNumber"`
	KhesraNumber      string                   `json:"khesraNumber"`
	DeedNumber        string                   `json:"deedNumber"`
	RegistryOffice    string                   `json:"registryOffice"`
	LandType          string                   `json:"landType"`
	Title             string                   `json:"title"`
	Location          string                   `json:"location"`
	Circle            string                   `json:"circle"`
	District          string                   `json:"district"`
	State             string                   `json:"state"`
	PinCode           string                   `json:"pinCode"`
	AreaSqFt          float64                  `json:"areaSqFt"`
	AreaUnit          string                   `json:"areaUnit"`
	Boundaries        LandBoundaries           `json:"boundaries"`
	EncumbranceStatus string                   `json:"encumbranceStatus"`
	DocumentHash      string                   `json:"documentHash"`
	Valuation         float64                  `json:"valuation"`
	PricePerToken     float64                  `json:"pricePerToken"`
	TotalTokens       int64                    `json:"totalTokens"`
	AvailableTokens   int64                    `json:"availableTokens"`
	TokenSymbol       string                   `json:"tokenSymbol"`
	OwnerID           string                   `json:"ownerId"`
	OwnerName         string                   `json:"ownerName"`
	CurrentOwners     []CurrentOwnerShare      `json:"currentOwners"`
	PreviousOwners    []OwnershipHistoryRecord `json:"previousOwners"`
	Status            string                   `json:"status"`
	TxID              string                   `json:"txId"`
	CreatedBy         string                   `json:"createdBy"`
}

type TransferReview struct {
	TransferID      string  `json:"transferId"`
	LandID          string  `json:"landId"`
	FromOwnerID     string  `json:"fromOwnerId"`
	ToOwnerID       string  `json:"toOwnerId"`
	ToOwnerName     string  `json:"toOwnerName"`
	ToRelation      string  `json:"toRelation"`
	ToParentOwnerID string  `json:"toParentOwnerId"`
	DeedNumber      string  `json:"deedNumber"`
	TokenAmount     int64   `json:"tokenAmount"`
	TotalPrice      float64 `json:"totalPrice"`
	RequestType     string  `json:"requestType"`
	Status          string  `json:"status"`
	PaymentID       string  `json:"paymentId"`
	PaymentStatus   string  `json:"paymentStatus"`
	ReviewedBy      string  `json:"reviewedBy"`
	Remarks         string  `json:"remarks"`
	TxID            string  `json:"txId"`
}

type ReviewDecisionInput struct {
	Remarks string `json:"remarks"`
}
