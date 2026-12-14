package services

import (
	"fmt"
	"log"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/land-registry/chaincode/utils"
)

// GetClientMSP retrieves the invoking client's MSP ID from the transaction identity.
func GetClientMSP(ctx contractapi.TransactionContextInterface) (string, error) {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return "", fmt.Errorf("failed to get client MSP ID: %w", err)
	}
	return mspID, nil
}

// RequireStateGovMSP enforces that only the State Government organization (StateGovMSP) can invoke the operation.
func RequireStateGovMSP(ctx contractapi.TransactionContextInterface) error {
	mspID, err := GetClientMSP(ctx)
	if err != nil {
		return err
	}
	if mspID != utils.StateGovMSP {
		log.Printf("[CC-FLOW] [AUTH] DENIED MSP=%s (required=%s)", mspID, utils.StateGovMSP)
		return fmt.Errorf("unauthorized MSP %q: operation is enabled for %s only", mspID, utils.StateGovMSP)
	}
	log.Printf("[CC-FLOW] [AUTH] OK MSP=%s verified for StateGovMSP-only operation", mspID)
	return nil
}

// RequireLandOperatorMSP enforces that only the Land Operator organization (LandOperatorMSP) can invoke the operation.
func RequireLandOperatorMSP(ctx contractapi.TransactionContextInterface) error {
	mspID, err := GetClientMSP(ctx)
	if err != nil {
		return err
	}
	if mspID != utils.LandOperatorMSP {
		log.Printf("[CC-FLOW] [AUTH] DENIED MSP=%s (required=%s)", mspID, utils.LandOperatorMSP)
		return fmt.Errorf("unauthorized MSP %q: operation is enabled for %s only", mspID, utils.LandOperatorMSP)
	}
	log.Printf("[CC-FLOW] [AUTH] OK MSP=%s verified for LandOperatorMSP-only operation", mspID)
	return nil
}

// RequireAuthorizedOrg enforces that the caller belongs to either StateGovMSP or LandOperatorMSP.
func RequireAuthorizedOrg(ctx contractapi.TransactionContextInterface) (string, error) {
	mspID, err := GetClientMSP(ctx)
	if err != nil {
		return "", err
	}
	if mspID != utils.StateGovMSP && mspID != utils.LandOperatorMSP {
		return "", fmt.Errorf("unauthorized MSP %q: expected %s or %s", mspID, utils.StateGovMSP, utils.LandOperatorMSP)
	}
	return mspID, nil
}
