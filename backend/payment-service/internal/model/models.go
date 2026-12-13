package model

import "time"

type Wallet struct {
	OwnerID          string    `json:"ownerId"`
	OwnerName        string    `json:"ownerName"`
	Currency         string    `json:"currency"`
	AvailableBalance float64   `json:"availableBalance"`
	EscrowBalance    float64   `json:"escrowBalance"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type PaymentTransaction struct {
	PaymentID    string    `json:"paymentId"`
	TransferID   string    `json:"transferId"`
	FromOwnerID  string    `json:"fromOwnerId"`
	ToOwnerID    string    `json:"toOwnerId"`
	Amount       float64   `json:"amount"`
	Currency     string    `json:"currency"`
	TxType       string    `json:"txType"`
	Status       string    `json:"status"`
	ProviderName string    `json:"providerName"`
	ProviderRef  string    `json:"providerRef"`
	Remarks      string    `json:"remarks"`
	CreatedAt    time.Time `json:"createdAt"`
}

type DepositWithdrawInput struct {
	OwnerID   string  `json:"ownerId" binding:"required"`
	OwnerName string  `json:"ownerName"`
	Amount    float64 `json:"amount" binding:"required,gt=0"`
	Remarks   string  `json:"remarks"`
}

type EscrowHoldInput struct {
	TransferID  string  `json:"transferId" binding:"required"`
	BuyerID     string  `json:"buyerId" binding:"required"`
	SellerID    string  `json:"sellerId" binding:"required"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	Description string  `json:"description"`
}

type EscrowSettleInput struct {
	TransferID string `json:"transferId" binding:"required"`
	Remarks    string `json:"remarks"`
}
