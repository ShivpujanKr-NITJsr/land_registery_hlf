package models

// LandToken represents a specific customer's token balance for a given land parcel.
type LandToken struct {
	DocType       string `json:"docType"`
	TokenID       string `json:"tokenId"`
	LandID        string `json:"landId"`
	TokenSymbol   string `json:"tokenSymbol"`
	OwnerID       string `json:"ownerId"`
	OwnerName     string `json:"ownerName"`
	Balance       int64  `json:"balance"`
	LockedBalance int64  `json:"lockedBalance"`
	Status        string `json:"status"`
	UpdatedAt     string `json:"updatedAt"`
}
