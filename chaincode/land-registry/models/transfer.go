package models

// TransferRequest tracks a buy or sell token transfer request through StateGov and LandOperator approvals.
type TransferRequest struct {
	DocType            string  `json:"docType"`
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
	CreatedAt          string  `json:"createdAt"`
	UpdatedAt          string  `json:"updatedAt"`
}
