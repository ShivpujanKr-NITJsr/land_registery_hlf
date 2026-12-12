package utils

const (
	// Organization MSP IDs
	StateGovMSP     = "StateGovMSP"
	LandOperatorMSP = "LandOperatorMSP"

	// CouchDB Document Types
	DocTypeLand         = "land"
	DocTypeLandToken    = "landToken"
	DocTypeTransfer     = "transfer"
	DocTypeVerification = "verification"

	// Land Statuses
	LandStatusCreated         = "CREATED"
	LandStatusVerified        = "VERIFIED"
	LandStatusListed          = "LISTED_FOR_SALE"
	LandStatusTransferPending = "TRANSFER_PENDING"
	LandStatusTransferred     = "TRANSFERRED"

	// Token Statuses
	TokenStatusActive = "ACTIVE"
	TokenStatusLocked = "LOCKED"

	// Transfer Statuses
	TransferStatusInitiated     = "INITIATED"
	TransferStatusStateApproved = "STATE_APPROVED"
	TransferStatusCompleted     = "COMPLETED"
	TransferStatusRejected      = "REJECTED"

	// Transfer Types
	TransferTypeBuy  = "BUY"
	TransferTypeSell = "SELL"

	// Chaincode Events
	EventLandCreated           = "LandCreated"
	EventLandVerified          = "LandVerified"
	EventLandListed            = "LandListed"
	EventTransferInitiated     = "TransferInitiated"
	EventTransferStateApproved = "TransferStateApproved"
	EventTokenTransferred      = "TokenTransferred"
	EventTransferRejected      = "TransferRejected"
)
