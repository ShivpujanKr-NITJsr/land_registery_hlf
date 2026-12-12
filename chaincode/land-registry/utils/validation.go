package utils

import (
	"fmt"
	"strings"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// RequireNonEmpty validates that a string field is non-empty after trimming.
func RequireNonEmpty(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("validation error: %s is required", field)
	}
	return nil
}

// RequirePositiveInt64 validates that an integer field is strictly positive.
func RequirePositiveInt64(field string, value int64) error {
	if value <= 0 {
		return fmt.Errorf("validation error: %s must be greater than zero", field)
	}
	return nil
}

// RequirePositiveFloat64 validates that a float field is strictly positive.
func RequirePositiveFloat64(field string, value float64) error {
	if value <= 0 {
		return fmt.Errorf("validation error: %s must be greater than zero", field)
	}
	return nil
}

// GetTxTimestampRFC3339 returns a deterministic transaction timestamp across all endorsing peers.
func GetTxTimestampRFC3339(ctx contractapi.TransactionContextInterface) (string, error) {
	ts, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return "", fmt.Errorf("failed to get tx timestamp: %w", err)
	}
	if ts == nil {
		return time.Unix(0, 0).UTC().Format(time.RFC3339), nil
	}
	return time.Unix(ts.Seconds, int64(ts.Nanos)).UTC().Format(time.RFC3339), nil
}

// LandKey builds the CouchDB state key for a land asset.
func LandKey(landID string) string {
	return "LAND_" + landID
}

// TokenKey builds the CouchDB state key for a (landID, ownerID) token balance.
func TokenKey(landID, ownerID string) string {
	return fmt.Sprintf("TOKEN_%s_%s", landID, ownerID)
}

// TransferKey builds the CouchDB state key for a transfer request.
func TransferKey(transferID string) string {
	return "TRANSFER_" + transferID
}

// VerificationKey builds the CouchDB state key for a verification record.
func VerificationKey(verificationID string) string {
	return "VERIFY_" + verificationID
}
