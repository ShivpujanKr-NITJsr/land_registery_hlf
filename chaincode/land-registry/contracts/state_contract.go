package contracts

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/land-registry/chaincode/models"
	"github.com/land-registry/chaincode/services"
)

// StateContract implements the State Government organization (StateGovMSP) smart contract.
// Only StateGovMSP is permitted to create land assets and approve initial state-level transfer reviews.
type StateContract struct {
	contractapi.Contract
	landSvc     *services.LandService
	transferSvc *services.TransferService
}

// NewStateContract constructs a StateContract with initialized domain services.
func NewStateContract() *StateContract {
	return &StateContract{
		landSvc:     services.NewLandService(),
		transferSvc: services.NewTransferService(),
	}
}

func (c *StateContract) ensureServices() {
	if c.landSvc == nil {
		c.landSvc = services.NewLandService()
	}
	if c.transferSvc == nil {
		c.transferSvc = services.NewTransferService()
	}
}

// CreateLand parses a JSON CreateLandInput payload, creates the real-world land asset with
// currentOwners[] hierarchy & previousOwners[] history, and mints tokens (strictly StateGovMSP only).
func (c *StateContract) CreateLand(ctx contractapi.TransactionContextInterface, landInputJSON string) (*models.Land, error) {
	c.ensureServices()
	log.Printf("[CC-FLOW] -> StateContract.CreateLand invoked (Tx=%s)", ctx.GetStub().GetTxID())
	var input models.CreateLandInput
	if err := json.Unmarshal([]byte(landInputJSON), &input); err != nil {
		return nil, fmt.Errorf("invalid CreateLand JSON payload: %w", err)
	}
	return c.landSvc.CreateLandAndMintTokens(ctx, input)
}

// VerifyLand records StateGov verification for an existing land parcel.
func (c *StateContract) VerifyLand(
	ctx contractapi.TransactionContextInterface,
	verificationID, landID, stateAdminID, remarks string,
) (*models.VerificationRecord, error) {
	c.ensureServices()
	if err := services.RequireStateGovMSP(ctx); err != nil {
		return nil, err
	}
	return c.landSvc.VerifyLand(ctx, verificationID, landID, stateAdminID, remarks)
}

// ListLandForSale lists available land tokens for purchase on the marketplace.
func (c *StateContract) ListLandForSale(
	ctx contractapi.TransactionContextInterface,
	landID, ownerID string,
	tokenAmount int64,
	pricePerToken float64,
) (*models.Land, error) {
	c.ensureServices()
	return c.landSvc.ListLandTokensForSale(ctx, landID, ownerID, tokenAmount, pricePerToken)
}

// InitiateTransfer records a customer buy/sell or family-share transfer request on the ledger and locks seller tokens.
func (c *StateContract) InitiateTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID, landID, fromOwnerID, toOwnerID, toOwnerName string,
	tokenAmount int64,
	totalPrice float64,
	requestType, paymentID, toRelation, toParentOwnerID, deedNumber string,
) (*models.TransferRequest, error) {
	c.ensureServices()
	log.Printf("[CC-FLOW] -> StateContract.InitiateTransfer invoked transferId=%s land=%s (%s -> %s, tokens=%d)", transferID, landID, fromOwnerID, toOwnerID, tokenAmount)
	return c.transferSvc.InitiateTransfer(
		ctx, transferID, landID, fromOwnerID, toOwnerID, toOwnerName,
		tokenAmount, totalPrice, requestType, paymentID, toRelation, toParentOwnerID, deedNumber,
	)
}

// ApproveTransfer approves an initiated buy/sell request at the State Government level (StateGovMSP only).
func (c *StateContract) ApproveTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID, stateAdminID, remarks string,
) (*models.TransferRequest, error) {
	c.ensureServices()
	log.Printf("[CC-FLOW] -> StateContract.ApproveTransfer invoked transferId=%s admin=%s", transferID, stateAdminID)
	return c.transferSvc.ApproveTransferByState(ctx, transferID, stateAdminID, remarks)
}

// RejectTransfer rejects a pending transfer request and unlocks seller tokens.
func (c *StateContract) RejectTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID, stateAdminID, reason string,
) (*models.TransferRequest, error) {
	c.ensureServices()
	if err := services.RequireStateGovMSP(ctx); err != nil {
		return nil, err
	}
	return c.transferSvc.RejectTransfer(ctx, transferID, stateAdminID, reason)
}

// GetLand fetches a land parcel by ID.
func (c *StateContract) GetLand(ctx contractapi.TransactionContextInterface, landID string) (*models.Land, error) {
	c.ensureServices()
	return c.landSvc.GetLand(ctx, landID)
}

// GetAllLands returns all land parcels from CouchDB.
func (c *StateContract) GetAllLands(ctx contractapi.TransactionContextInterface) ([]*models.Land, error) {
	c.ensureServices()
	return c.landSvc.QueryAllLands(ctx)
}

// GetTokensByOwner returns all land token balances held by an owner.
func (c *StateContract) GetTokensByOwner(ctx contractapi.TransactionContextInterface, ownerID string) ([]*models.LandToken, error) {
	c.ensureServices()
	return c.landSvc.QueryTokensByOwner(ctx, ownerID)
}

// GetTransfer fetches a transfer request by ID.
func (c *StateContract) GetTransfer(ctx contractapi.TransactionContextInterface, transferID string) (*models.TransferRequest, error) {
	c.ensureServices()
	return c.transferSvc.GetTransfer(ctx, transferID)
}

// GetAllTransfers returns all transfer requests from CouchDB.
func (c *StateContract) GetAllTransfers(ctx contractapi.TransactionContextInterface) ([]*models.TransferRequest, error) {
	c.ensureServices()
	return c.transferSvc.QueryAllTransfers(ctx)
}
