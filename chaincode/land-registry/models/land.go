package models

// Land represents a registered land parcel and its tokenized representation on CouchDB.
type Land struct {
	DocType         string  `json:"docType"`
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
	CreatedByOrg    string  `json:"createdByOrg"`
	VerifiedByState bool    `json:"verifiedByState"`
	VerifiedByOp    bool    `json:"verifiedByOperator"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}
