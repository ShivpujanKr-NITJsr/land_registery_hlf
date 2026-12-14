package contracts

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/land-registry/chaincode/models"
	"github.com/land-registry/chaincode/services"
)

// OperatorContract implements the Land Operator organization (LandOperatorMSP) smart contract.
// It shares the land creation interface (which strictly enforces StateGovMSP authorization)
// and handles final operator verification, atomic token transfer, and ownership history updates.
type OperatorContract struct {
	contractapi.Contract
	landSvc     *services.LandService
	transferSvc *services.TransferService
}

// NewOperatorContract constructs an OperatorContract with initialized domain services.
func NewOperatorContract() *OperatorContract {
	return &OperatorContract{
		landSvc:     services.NewLandService(),
		transferSvc: services.NewTransferService(),
	}
}

func (c *OperatorContract) ensureServices() {
	if c.landSvc == nil {
		c.landSvc = services.NewLandService()
	}
	if c.transferSvc == nil {
		c.transferSvc = services.NewTransferService()
	}
}

// CreateLand exposes the land creation endpoint on OperatorContract as well,
// while strictly enforcing StateGovMSP so creation succeeds ONLY when invoked by the State Government org.
func (c *OperatorContract) CreateLand(ctx contractapi.TransactionContextInterface, landInputJSON string) (*models.Land, error) {
	c.ensureServices()
	log.Printf("[CC-FLOW] -> OperatorContract.CreateLand invoked (Tx=%s) [will enforce StateGovMSP]", ctx.GetStub().GetTxID())
	var input models.CreateLandInput
	if err := json.Unmarshal([]byte(landInputJSON), &input); err != nil {
		return nil, fmt.Errorf("invalid CreateLand JSON payload: %w", err)
	}
	return c.landSvc.CreateLandAndMintTokens(ctx, input)
}

// VerifyLandRecord records LandOperator verification for a land parcel (LandOperatorMSP only).
func (c *OperatorContract) VerifyLandRecord(
	ctx contractapi.TransactionContextInterface,
	verificationID, landID, operatorAdminID, remarks string,
) (*models.VerificationRecord, error) {
	c.ensureServices()
	if err := services.RequireLandOperatorMSP(ctx); err != nil {
		return nil, err
	}
	return c.landSvc.VerifyLand(ctx, verificationID, landID, operatorAdminID, remarks)
}

// ListLandForSale lists available land tokens for purchase.
func (c *OperatorContract) ListLandForSale(
	ctx contractapi.TransactionContextInterface,
	landID, ownerID string,
	tokenAmount int64,
	pricePerToken float64,
) (*models.Land, error) {
	c.ensureServices()
	return c.landSvc.ListLandTokensForSale(ctx, landID, ownerID, tokenAmount, pricePerToken)
}

// InitiateTransfer records a buy/sell transfer request on the ledger.
func (c *OperatorContract) InitiateTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID, landID, fromOwnerID, toOwnerID, toOwnerName string,
	tokenAmount int64,
	totalPrice float64,
	requestType, paymentID, toRelation, toParentOwnerID, deedNumber string,
) (*models.TransferRequest, error) {
	c.ensureServices()
	return c.transferSvc.InitiateTransfer(
		ctx, transferID, landID, fromOwnerID, toOwnerID, toOwnerName,
		tokenAmount, totalPrice, requestType, paymentID, toRelation, toParentOwnerID, deedNumber,
	)
}

// VerifyAndTransferTokens performs final LandOperator verification and commits the token transfer,
// updating currentOwners[] and previousOwners[] on the ledger.
func (c *OperatorContract) VerifyAndTransferTokens(
	ctx contractapi.TransactionContextInterface,
	transferID, operatorAdminID, remarks string,
) (*models.TransferRequest, error) {
	c.ensureServices()
	log.Printf("[CC-FLOW] -> OperatorContract.VerifyAndTransferTokens invoked transferId=%s admin=%s", transferID, operatorAdminID)
	return c.transferSvc.ExecuteTokenTransfer(ctx, transferID, operatorAdminID, remarks)
}

// TransferLand is an alias for VerifyAndTransferTokens for direct transfer-land invocation clarity.
func (c *OperatorContract) TransferLand(
	ctx contractapi.TransactionContextInterface,
	transferID, operatorAdminID, remarks string,
) (*models.TransferRequest, error) {
	c.ensureServices()
	return c.transferSvc.ExecuteTokenTransfer(ctx, transferID, operatorAdminID, remarks)
}

// RejectTransfer rejects a state-approved transfer at the operator stage and unlocks seller tokens.
func (c *OperatorContract) RejectTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID, operatorAdminID, reason string,
) (*models.TransferRequest, error) {
	c.ensureServices()
	if err := services.RequireLandOperatorMSP(ctx); err != nil {
		return nil, err
	}
	return c.transferSvc.RejectTransfer(ctx, transferID, operatorAdminID, reason)
}

// GetLand fetches a land parcel by ID.
func (c *OperatorContract) GetLand(ctx contractapi.TransactionContextInterface, landID string) (*models.Land, error) {
	c.ensureServices()
	return c.landSvc.GetLand(ctx, landID)
}

// GetAllLands returns all land parcels from CouchDB.
func (c *OperatorContract) GetAllLands(ctx contractapi.TransactionContextInterface) ([]*models.Land, error) {
	c.ensureServices()
	return c.landSvc.QueryAllLands(ctx)
}

// GetTokensByLand returns all token holders for a specific land parcel.
func (c *OperatorContract) GetTokensByLand(ctx contractapi.TransactionContextInterface, landID string) ([]*models.LandToken, error) {
	c.ensureServices()
	return c.landSvc.QueryTokensByLand(ctx, landID)
}

// GetTokensByOwner returns all token balances for an owner.
func (c *OperatorContract) GetTokensByOwner(ctx contractapi.TransactionContextInterface, ownerID string) ([]*models.LandToken, error) {
	c.ensureServices()
	return c.landSvc.QueryTokensByOwner(ctx, ownerID)
}

// GetTransfer fetches a transfer request by ID.
func (c *OperatorContract) GetTransfer(ctx contractapi.TransactionContextInterface, transferID string) (*models.TransferRequest, error) {
	c.ensureServices()
	return c.transferSvc.GetTransfer(ctx, transferID)
}

// GetAllTransfers returns all transfer requests from CouchDB.
func (c *OperatorContract) GetAllTransfers(ctx contractapi.TransactionContextInterface) ([]*models.TransferRequest, error) {
	c.ensureServices()
	return c.transferSvc.QueryAllTransfers(ctx)
}

// GetVerificationsByLand returns all verification audit records for a land parcel.
func (c *OperatorContract) GetVerificationsByLand(ctx contractapi.TransactionContextInterface, landID string) ([]*models.VerificationRecord, error) {
	c.ensureServices()
	return c.landSvc.QueryVerificationsByLand(ctx, landID)
}
