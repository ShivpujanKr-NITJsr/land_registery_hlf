package models

// LandBoundaries captures the 4 directional real-world boundaries (Chauhaddi) of a land parcel.
type LandBoundaries struct {
	North string `json:"north"`
	South string `json:"south"`
	East  string `json:"east"`
	West  string `json:"west"`
}

// CurrentOwnerShare represents an active owner or co-owner (e.g., Father, Sons, Joint Holders) in the ownership hierarchy.
type CurrentOwnerShare struct {
	OwnerID       string  `json:"ownerId"`
	OwnerName     string  `json:"ownerName"`
	Relation      string  `json:"relation"`      // SELF, FATHER, MOTHER, SON, DAUGHTER, SPOUSE, JOINT_HOLDER, BUYER
	ParentOwnerID string  `json:"parentOwnerId"` // Links heir/co-owner to parent in hierarchy (e.g. Son -> Father)
	Tokens        int64   `json:"tokens"`
	SharePercent  float64 `json:"sharePercent"`
	DeedNumber    string  `json:"deedNumber"`
	AcquiredAt    string  `json:"acquiredAt"`
}

// OwnershipHistoryRecord represents a past owner stored chronologically in Land.PreviousOwners[].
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

// Land represents a real-world land parcel with ownership hierarchy, historical owners, and tokenized shares on CouchDB.
type Land struct {
	DocType           string                   `json:"docType"`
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
	CreatedByOrg      string                   `json:"createdByOrg"`
	VerifiedByState   bool                     `json:"verifiedByState"`
	VerifiedByOp      bool                     `json:"verifiedByOperator"`
	CreatedAt         string                   `json:"createdAt"`
	UpdatedAt         string                   `json:"updatedAt"`
}

// CreateLandInput defines the JSON payload accepted by CreateLand.
type CreateLandInput struct {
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
	OwnerID           string                   `json:"ownerId"`
	OwnerName         string                   `json:"ownerName"`
	CurrentOwners     []CurrentOwnerShare      `json:"currentOwners"`
	PreviousOwners    []OwnershipHistoryRecord `json:"previousOwners"`
}
