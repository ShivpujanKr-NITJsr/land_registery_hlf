package models

// VerificationRecord stores an immutable audit entry when StateGov or LandOperator verifies land or transfer records.
type VerificationRecord struct {
	DocType        string `json:"docType"`
	VerificationID string `json:"verificationId"`
	LandID         string `json:"landId"`
	TransferID     string `json:"transferId"`
	VerifiedByOrg  string `json:"verifiedByOrg"`
	VerifiedByID   string `json:"verifiedById"`
	Decision       string `json:"decision"`
	Remarks        string `json:"remarks"`
	VerifiedAt     string `json:"verifiedAt"`
}
