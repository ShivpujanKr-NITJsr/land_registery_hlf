package model

import "time"

type OperatorAdmin struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	LicenseNo    string    `json:"licenseNo"`
	CreatedAt    time.Time `json:"createdAt"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type OperatorTransferItem struct {
	TransferID         string  `json:"transferId"`
	LandID             string  `json:"landId"`
	FromOwnerID        string  `json:"fromOwnerId"`
	ToOwnerID          string  `json:"toOwnerId"`
	ToOwnerName        string  `json:"toOwnerName"`
	TokenAmount        int64   `json:"tokenAmount"`
	TotalPrice         float64 `json:"totalPrice"`
	RequestType        string  `json:"requestType"`
	Status             string  `json:"status"`
	PaymentID          string  `json:"paymentId"`
	PaymentStatus      string  `json:"paymentStatus"`
	StateApprovedBy    string  `json:"stateApprovedBy"`
	OperatorApprovedBy string  `json:"operatorApprovedBy"`
	ReviewedBy         string  `json:"reviewedBy"`
	Remarks            string  `json:"remarks"`
	TxID               string  `json:"txId"`
}

type LandVerification struct {
	VerificationID string    `json:"verificationId"`
	LandID         string    `json:"landId"`
	VerifiedBy     string    `json:"verifiedBy"`
	Status         string    `json:"status"`
	Remarks        string    `json:"remarks"`
	TxID           string    `json:"txId"`
	VerifiedAt     time.Time `json:"verifiedAt"`
}

type LedgerEvent struct {
	ID          int64     `json:"id"`
	EventName   string    `json:"eventName"`
	TxID        string    `json:"txId"`
	BlockNumber uint64    `json:"blockNumber"`
	PayloadJSON string    `json:"payloadJson"`
	ProcessedAt time.Time `json:"processedAt"`
}

type DecisionInput struct {
	Remarks string `json:"remarks"`
}
