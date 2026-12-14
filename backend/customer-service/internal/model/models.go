package model

import "time"

type Customer struct {
	ID           string    `json:"id"`
	FullName     string    `json:"fullName"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Phone        string    `json:"phone"`
	KYCStatus    string    `json:"kycStatus"`
	CreatedAt    time.Time `json:"createdAt"`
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

type Land struct {
	LandID             string                   `json:"landId"`
	ParcelNumber       string                   `json:"parcelNumber"`
	SurveyNumber       string                   `json:"surveyNumber"`
	KhataNumber        string                   `json:"khataNumber"`
	KhesraNumber       string                   `json:"khesraNumber"`
	DeedNumber         string                   `json:"deedNumber"`
	RegistryOffice     string                   `json:"registryOffice"`
	LandType           string                   `json:"landType"`
	Title              string                   `json:"title"`
	Location           string                   `json:"location"`
	Circle             string                   `json:"circle"`
	District           string                   `json:"district"`
	State              string                   `json:"state"`
	PinCode            string                   `json:"pinCode"`
	AreaSqFt           float64                  `json:"areaSqFt"`
	AreaUnit           string                   `json:"areaUnit"`
	Boundaries         LandBoundaries           `json:"boundaries"`
	EncumbranceStatus  string                   `json:"encumbranceStatus"`
	DocumentHash       string                   `json:"documentHash"`
	Valuation          float64                  `json:"valuation"`
	PricePerToken      float64                  `json:"pricePerToken"`
	TotalTokens        int64                    `json:"totalTokens"`
	AvailableTokens    int64                    `json:"availableTokens"`
	TokenSymbol        string                   `json:"tokenSymbol"`
	OwnerID            string                   `json:"ownerId"`
	OwnerName          string                   `json:"ownerName"`
	CurrentOwners      []CurrentOwnerShare      `json:"currentOwners"`
	PreviousOwners     []OwnershipHistoryRecord `json:"previousOwners"`
	Status             string                   `json:"status"`
	VerifiedByState    bool                     `json:"verifiedByState"`
	VerifiedByOperator bool                     `json:"verifiedByOperator"`
}

type LandToken struct {
	TokenID       string `json:"tokenId"`
	LandID        string `json:"landId"`
	TokenSymbol   string `json:"tokenSymbol"`
	OwnerID       string `json:"ownerId"`
	OwnerName     string `json:"ownerName"`
	Balance       int64  `json:"balance"`
	LockedBalance int64  `json:"lockedBalance"`
	Status        string `json:"status"`
}

type TransferRequest struct {
	TransferID         string  `json:"transferId"`
	LandID             string  `json:"landId"`
	FromOwnerID        string  `json:"fromOwnerId"`
	ToOwnerID          string  `json:"toOwnerId"`
	ToOwnerName        string  `json:"toOwnerName"`
	ToRelation         string  `json:"toRelation"`
	ToParentOwnerID    string  `json:"toParentOwnerId"`
	DeedNumber         string  `json:"deedNumber"`
	TokenAmount        int64   `json:"tokenAmount"`
	TotalPrice         float64 `json:"totalPrice"`
	RequestType        string  `json:"requestType"`
	Status             string  `json:"status"`
	PaymentID          string  `json:"paymentId"`
	PaymentStatus      string  `json:"paymentStatus"`
	StateApprovedBy    string  `json:"stateApprovedBy"`
	OperatorApprovedBy string  `json:"operatorApprovedBy"`
	RejectionReason    string  `json:"rejectionReason"`
	TxID               string  `json:"txId"`
}

type RegisterRequest struct {
	FullName string `json:"fullName" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Phone    string `json:"phone"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type InitiateTransferInput struct {
	LandID          string `json:"landId" binding:"required"`
	FromOwnerID     string `json:"fromOwnerId"`
	ToOwnerID       string `json:"toOwnerId"`
	ToOwnerName     string `json:"toOwnerName"`
	ToRelation      string `json:"toRelation"`
	ToParentOwnerID string `json:"toParentOwnerId"`
	DeedNumber      string `json:"deedNumber"`
	TokenAmount     int64  `json:"tokenAmount" binding:"required,gt=0"`
	RequestType     string `json:"requestType" binding:"required"` // BUY or SELL
}

type ListLandInput struct {
	TokenAmount   int64   `json:"tokenAmount" binding:"required,gt=0"`
	PricePerToken float64 `json:"pricePerToken" binding:"required,gt=0"`
}

type WalletAmountInput struct {
	Amount  float64 `json:"amount" binding:"required,gt=0"`
	Remarks string  `json:"remarks"`
}
