package services

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/land-registry/chaincode/models"
	"github.com/land-registry/chaincode/utils"
)

// TransferService manages buy/sell initiation, StateGov approval, and LandOperator token transfer execution.
type TransferService struct {
	landSvc *LandService
}

// NewTransferService creates a new TransferService instance.
func NewTransferService() *TransferService {
	return &TransferService{
		landSvc: NewLandService(),
	}
}

// InitiateTransfer creates a transfer request and locks the seller's tokens to prevent double-spending.
func (s *TransferService) InitiateTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID, landID, fromOwnerID, toOwnerID, toOwnerName string,
	tokenAmount int64,
	totalPrice float64,
	requestType, paymentID, toRelation, toParentOwnerID, deedNumber string,
) (*models.TransferRequest, error) {
	if _, err := RequireAuthorizedOrg(ctx); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("transferId", transferID); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("landId", landID); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("fromOwnerId", fromOwnerID); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("toOwnerId", toOwnerID); err != nil {
		return nil, err
	}
	if fromOwnerID == toOwnerID {
		return nil, fmt.Errorf("validation error: fromOwnerId and toOwnerId must be different")
	}
	if err := utils.RequirePositiveInt64("tokenAmount", tokenAmount); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveFloat64("totalPrice", totalPrice); err != nil {
		return nil, err
	}
	if requestType != utils.TransferTypeBuy && requestType != utils.TransferTypeSell {
		return nil, fmt.Errorf("validation error: requestType must be BUY or SELL")
	}

	transferKey := utils.TransferKey(transferID)
	existing, err := ctx.GetStub().GetState(transferKey)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("transfer %s already exists", transferID)
	}

	land, err := s.landSvc.GetLand(ctx, landID)
	if err != nil {
		return nil, err
	}

	sellerToken, err := s.landSvc.GetTokenBalance(ctx, landID, fromOwnerID)
	if err != nil {
		return nil, err
	}
	if sellerToken.Balance < tokenAmount {
		return nil, fmt.Errorf("insufficient seller token balance: available %d, requested %d", sellerToken.Balance, tokenAmount)
	}

	now, err := utils.GetTxTimestampRFC3339(ctx)
	if err != nil {
		return nil, err
	}

	// Lock seller tokens until approved & committed or rejected
	sellerToken.Balance -= tokenAmount
	sellerToken.LockedBalance += tokenAmount
	if sellerToken.Balance == 0 && sellerToken.LockedBalance > 0 {
		sellerToken.Status = utils.TokenStatusLocked
	}
	sellerToken.UpdatedAt = now

	sellerBytes, err := json.Marshal(sellerToken)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(sellerToken.TokenID, sellerBytes); err != nil {
		return nil, err
	}

	land.Status = utils.LandStatusTransferPending
	land.UpdatedAt = now
	landBytes, err := json.Marshal(land)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(utils.LandKey(landID), landBytes); err != nil {
		return nil, err
	}

	if toOwnerName == "" {
		toOwnerName = toOwnerID
	}
	if strings.TrimSpace(toRelation) == "" {
		toRelation = "BUYER"
	}

	paymentStatus := "NONE"
	if paymentID != "" {
		paymentStatus = "HELD"
	}

	transfer := &models.TransferRequest{
		DocType:         utils.DocTypeTransfer,
		TransferID:      transferID,
		LandID:          landID,
		FromOwnerID:     fromOwnerID,
		ToOwnerID:       toOwnerID,
		ToOwnerName:     toOwnerName,
		ToRelation:      toRelation,
		ToParentOwnerID: toParentOwnerID,
		DeedNumber:      deedNumber,
		TokenAmount:     tokenAmount,
		TotalPrice:      totalPrice,
		RequestType:     requestType,
		Status:          utils.TransferStatusInitiated,
		PaymentID:       paymentID,
		PaymentStatus:   paymentStatus,
		TxID:            ctx.GetStub().GetTxID(),
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	transferBytes, err := json.Marshal(transfer)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(transferKey, transferBytes); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(transfer)
	if err := ctx.GetStub().SetEvent(utils.EventTransferInitiated, eventPayload); err != nil {
		return nil, err
	}
	log.Printf("[CC-FLOW] [TransferService.InitiateTransfer] PutState(%s, locked=%d) + PutState(%s, status=INITIATED) + SetEvent(%s)",
		sellerToken.TokenID, sellerToken.LockedBalance, transferKey, utils.EventTransferInitiated)

	return transfer, nil
}

// ApproveTransferByState transitions an initiated transfer to STATE_APPROVED (StateGovMSP only).
func (s *TransferService) ApproveTransferByState(
	ctx contractapi.TransactionContextInterface,
	transferID, stateAdminID, remarks string,
) (*models.TransferRequest, error) {
	if err := RequireStateGovMSP(ctx); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("stateAdminId", stateAdminID); err != nil {
		return nil, err
	}

	transfer, err := s.GetTransfer(ctx, transferID)
	if err != nil {
		return nil, err
	}
	if transfer.Status != utils.TransferStatusInitiated {
		return nil, fmt.Errorf("transfer %s must be in %s status (current: %s)", transferID, utils.TransferStatusInitiated, transfer.Status)
	}

	now, err := utils.GetTxTimestampRFC3339(ctx)
	if err != nil {
		return nil, err
	}

	transfer.Status = utils.TransferStatusStateApproved
	transfer.StateApprovedBy = stateAdminID
	transfer.TxID = ctx.GetStub().GetTxID()
	transfer.UpdatedAt = now

	transferBytes, err := json.Marshal(transfer)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(utils.TransferKey(transferID), transferBytes); err != nil {
		return nil, err
	}

	verID := fmt.Sprintf("STATE_%s", transferID)
	verRec := &models.VerificationRecord{
		DocType:        utils.DocTypeVerification,
		VerificationID: verID,
		LandID:         transfer.LandID,
		TransferID:     transferID,
		VerifiedByOrg:  utils.StateGovMSP,
		VerifiedByID:   stateAdminID,
		Decision:       "APPROVED",
		Remarks:        remarks,
		VerifiedAt:     now,
	}
	verBytes, _ := json.Marshal(verRec)
	if err := ctx.GetStub().PutState(utils.VerificationKey(verID), verBytes); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(transfer)
	if err := ctx.GetStub().SetEvent(utils.EventTransferStateApproved, eventPayload); err != nil {
		return nil, err
	}
	log.Printf("[CC-FLOW] [TransferService.ApproveTransferByState] PutState(%s, status=STATE_APPROVED) + PutState(%s) + SetEvent(%s)",
		utils.TransferKey(transferID), utils.VerificationKey(verID), utils.EventTransferStateApproved)

	return transfer, nil
}

// ExecuteTokenTransfer performs the final LandOperatorMSP verification, transfers locked tokens to the buyer,
// updates Land.CurrentOwners[] hierarchy, and archives exited owners into Land.PreviousOwners[].
func (s *TransferService) ExecuteTokenTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID, operatorAdminID, remarks string,
) (*models.TransferRequest, error) {
	if err := RequireLandOperatorMSP(ctx); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("operatorAdminId", operatorAdminID); err != nil {
		return nil, err
	}

	transfer, err := s.GetTransfer(ctx, transferID)
	if err != nil {
		return nil, err
	}
	if transfer.Status != utils.TransferStatusStateApproved {
		return nil, fmt.Errorf("transfer %s must be %s before operator execution (current: %s)", transferID, utils.TransferStatusStateApproved, transfer.Status)
	}

	land, err := s.landSvc.GetLand(ctx, transfer.LandID)
	if err != nil {
		return nil, err
	}

	sellerToken, err := s.landSvc.GetTokenBalance(ctx, transfer.LandID, transfer.FromOwnerID)
	if err != nil {
		return nil, err
	}
	if sellerToken.LockedBalance < transfer.TokenAmount {
		return nil, fmt.Errorf("locked balance mismatch for seller %s: locked %d, transfer %d", transfer.FromOwnerID, sellerToken.LockedBalance, transfer.TokenAmount)
	}

	now, err := utils.GetTxTimestampRFC3339(ctx)
	if err != nil {
		return nil, err
	}
	txID := ctx.GetStub().GetTxID()

	// Deduct from seller's locked balance
	sellerToken.LockedBalance -= transfer.TokenAmount
	if sellerToken.Balance > 0 {
		sellerToken.Status = utils.TokenStatusActive
	}
	sellerToken.UpdatedAt = now
	sellerBytes, err := json.Marshal(sellerToken)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(sellerToken.TokenID, sellerBytes); err != nil {
		return nil, err
	}

	// Credit buyer's LandToken balance (create if new holder)
	buyerTokenKey := utils.TokenKey(transfer.LandID, transfer.ToOwnerID)
	buyerData, err := ctx.GetStub().GetState(buyerTokenKey)
	if err != nil {
		return nil, err
	}

	var buyerToken *models.LandToken
	if buyerData == nil {
		buyerToken = &models.LandToken{
			DocType:       utils.DocTypeLandToken,
			TokenID:       buyerTokenKey,
			LandID:        transfer.LandID,
			TokenSymbol:   land.TokenSymbol,
			OwnerID:       transfer.ToOwnerID,
			OwnerName:     transfer.ToOwnerName,
			Balance:       transfer.TokenAmount,
			LockedBalance: 0,
			Status:        utils.TokenStatusActive,
			UpdatedAt:     now,
		}
	} else {
		buyerToken = &models.LandToken{}
		if err := json.Unmarshal(buyerData, buyerToken); err != nil {
			return nil, err
		}
		buyerToken.Balance += transfer.TokenAmount
		buyerToken.Status = utils.TokenStatusActive
		if transfer.ToOwnerName != "" {
			buyerToken.OwnerName = transfer.ToOwnerName
		}
		buyerToken.UpdatedAt = now
	}

	buyerBytes, err := json.Marshal(buyerToken)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(buyerTokenKey, buyerBytes); err != nil {
		return nil, err
	}

	// Update CurrentOwners[] hierarchy and PreviousOwners[] history
	s.applyOwnershipChanges(land, transfer, sellerToken, buyerToken, now, txID)

	if land.AvailableTokens >= transfer.TokenAmount {
		land.AvailableTokens -= transfer.TokenAmount
	} else {
		land.AvailableTokens = 0
	}
	if land.AvailableTokens > 0 {
		land.Status = utils.LandStatusListed
	} else {
		land.Status = utils.LandStatusTransferred
	}
	land.VerifiedByOp = true
	land.UpdatedAt = now

	landBytes, err := json.Marshal(land)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(utils.LandKey(land.LandID), landBytes); err != nil {
		return nil, err
	}

	// Finalize TransferRequest
	transfer.Status = utils.TransferStatusCompleted
	if transfer.PaymentID != "" {
		transfer.PaymentStatus = "SETTLED"
	}
	transfer.OperatorApprovedBy = operatorAdminID
	transfer.TxID = txID
	transfer.UpdatedAt = now

	transferBytes, err := json.Marshal(transfer)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(utils.TransferKey(transferID), transferBytes); err != nil {
		return nil, err
	}

	verID := fmt.Sprintf("OP_%s", transferID)
	verRec := &models.VerificationRecord{
		DocType:        utils.DocTypeVerification,
		VerificationID: verID,
		LandID:         transfer.LandID,
		TransferID:     transferID,
		VerifiedByOrg:  utils.LandOperatorMSP,
		VerifiedByID:   operatorAdminID,
		Decision:       "COMPLETED",
		Remarks:        remarks,
		VerifiedAt:     now,
	}
	verBytes, _ := json.Marshal(verRec)
	if err := ctx.GetStub().PutState(utils.VerificationKey(verID), verBytes); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(map[string]interface{}{
		"transfer":    transfer,
		"land":        land,
		"sellerToken": sellerToken,
		"buyerToken":  buyerToken,
	})
	if err := ctx.GetStub().SetEvent(utils.EventTokenTransferred, eventPayload); err != nil {
		return nil, err
	}
	log.Printf("[CC-FLOW] [TransferService.ExecuteTokenTransfer] PutState(seller=%s bal=%d, buyer=%s bal=%d) + PutState(%s curOwners=%d prevOwners=%d) + SetEvent(%s)",
		sellerToken.TokenID, sellerToken.Balance, buyerTokenKey, buyerToken.Balance, utils.LandKey(land.LandID), len(land.CurrentOwners), len(land.PreviousOwners), utils.EventTokenTransferred)

	return transfer, nil
}

func (s *TransferService) applyOwnershipChanges(
	land *models.Land,
	transfer *models.TransferRequest,
	sellerToken, buyerToken *models.LandToken,
	now, txID string,
) {
	if land.CurrentOwners == nil {
		land.CurrentOwners = []models.CurrentOwnerShare{}
	}
	if land.PreviousOwners == nil {
		land.PreviousOwners = []models.OwnershipHistoryRecord{}
	}

	sellerRemaining := sellerToken.Balance + sellerToken.LockedBalance
	updatedCurrent := make([]models.CurrentOwnerShare, 0, len(land.CurrentOwners)+1)
	buyerFound := false

	for _, co := range land.CurrentOwners {
		if co.OwnerID == transfer.FromOwnerID {
			if sellerRemaining == 0 {
				// Full exit: archive seller into PreviousOwners[]
				land.PreviousOwners = append(land.PreviousOwners, models.OwnershipHistoryRecord{
					OwnerID:       co.OwnerID,
					OwnerName:     co.OwnerName,
					Relation:      co.Relation,
					ParentOwnerID: co.ParentOwnerID,
					TokensHeld:    co.Tokens,
					SharePercent:  co.SharePercent,
					DeedNumber:    co.DeedNumber,
					AcquiredAt:    co.AcquiredAt,
					TransferredAt: now,
					TxID:          txID,
				})
				continue
			}
			co.Tokens = sellerRemaining
			co.SharePercent = math.Round((float64(co.Tokens)*100.0/float64(land.TotalTokens))*100) / 100
			updatedCurrent = append(updatedCurrent, co)
			continue
		}

		if co.OwnerID == transfer.ToOwnerID {
			buyerFound = true
			co.Tokens = buyerToken.Balance + buyerToken.LockedBalance
			co.SharePercent = math.Round((float64(co.Tokens)*100.0/float64(land.TotalTokens))*100) / 100
			if transfer.ToOwnerName != "" {
				co.OwnerName = transfer.ToOwnerName
			}
			updatedCurrent = append(updatedCurrent, co)
			continue
		}

		updatedCurrent = append(updatedCurrent, co)
	}

	if !buyerFound {
		rel := strings.TrimSpace(transfer.ToRelation)
		if rel == "" {
			rel = "BUYER"
		}
		deed := strings.TrimSpace(transfer.DeedNumber)
		if deed == "" {
			deed = fmt.Sprintf("DEED-%s", transfer.TransferID)
		}
		buyerTotal := buyerToken.Balance + buyerToken.LockedBalance
		updatedCurrent = append(updatedCurrent, models.CurrentOwnerShare{
			OwnerID:       transfer.ToOwnerID,
			OwnerName:     buyerToken.OwnerName,
			Relation:      rel,
			ParentOwnerID: transfer.ToParentOwnerID,
			Tokens:        buyerTotal,
			SharePercent:  math.Round((float64(buyerTotal)*100.0/float64(land.TotalTokens))*100) / 100,
			DeedNumber:    deed,
			AcquiredAt:    now,
		})
	}

	land.CurrentOwners = updatedCurrent
	if len(land.CurrentOwners) > 0 {
		primary := land.CurrentOwners[0]
		for _, co := range land.CurrentOwners {
			if co.Tokens > primary.Tokens {
				primary = co
			}
		}
		land.OwnerID = primary.OwnerID
		land.OwnerName = primary.OwnerName
	}
}

// RejectTransfer rejects a pending transfer and unlocks the seller's tokens.
func (s *TransferService) RejectTransfer(
	ctx contractapi.TransactionContextInterface,
	transferID, actorID, reason string,
) (*models.TransferRequest, error) {
	mspID, err := RequireAuthorizedOrg(ctx)
	if err != nil {
		return nil, err
	}

	transfer, err := s.GetTransfer(ctx, transferID)
	if err != nil {
		return nil, err
	}
	if transfer.Status == utils.TransferStatusCompleted || transfer.Status == utils.TransferStatusRejected {
		return nil, fmt.Errorf("transfer %s is already finalized (%s)", transferID, transfer.Status)
	}

	sellerToken, err := s.landSvc.GetTokenBalance(ctx, transfer.LandID, transfer.FromOwnerID)
	if err != nil {
		return nil, err
	}
	now, err := utils.GetTxTimestampRFC3339(ctx)
	if err != nil {
		return nil, err
	}

	if sellerToken.LockedBalance >= transfer.TokenAmount {
		sellerToken.LockedBalance -= transfer.TokenAmount
		sellerToken.Balance += transfer.TokenAmount
	}
	sellerToken.Status = utils.TokenStatusActive
	sellerToken.UpdatedAt = now
	sellerBytes, _ := json.Marshal(sellerToken)
	if err := ctx.GetStub().PutState(sellerToken.TokenID, sellerBytes); err != nil {
		return nil, err
	}

	land, err := s.landSvc.GetLand(ctx, transfer.LandID)
	if err == nil {
		if land.AvailableTokens > 0 {
			land.Status = utils.LandStatusListed
		} else {
			land.Status = utils.LandStatusCreated
		}
		land.UpdatedAt = now
		landBytes, _ := json.Marshal(land)
		_ = ctx.GetStub().PutState(utils.LandKey(land.LandID), landBytes)
	}

	transfer.Status = utils.TransferStatusRejected
	if transfer.PaymentID != "" {
		transfer.PaymentStatus = "REFUNDED"
	}
	transfer.RejectionReason = fmt.Sprintf("[%s:%s] %s", mspID, actorID, reason)
	transfer.TxID = ctx.GetStub().GetTxID()
	transfer.UpdatedAt = now

	transferBytes, _ := json.Marshal(transfer)
	if err := ctx.GetStub().PutState(utils.TransferKey(transferID), transferBytes); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(transfer)
	if err := ctx.GetStub().SetEvent(utils.EventTransferRejected, eventPayload); err != nil {
		return nil, err
	}
	log.Printf("[CC-FLOW] [TransferService.RejectTransfer] Unlocked %d tokens on %s + PutState(%s, status=REJECTED) + SetEvent(%s)",
		transfer.TokenAmount, sellerToken.TokenID, utils.TransferKey(transferID), utils.EventTransferRejected)

	return transfer, nil
}

// GetTransfer retrieves a transfer request by ID.
func (s *TransferService) GetTransfer(ctx contractapi.TransactionContextInterface, transferID string) (*models.TransferRequest, error) {
	if err := utils.RequireNonEmpty("transferId", transferID); err != nil {
		return nil, err
	}
	data, err := ctx.GetStub().GetState(utils.TransferKey(transferID))
	if err != nil {
		return nil, fmt.Errorf("failed to read transfer %s: %w", transferID, err)
	}
	if data == nil {
		return nil, fmt.Errorf("transfer %s not found", transferID)
	}
	var transfer models.TransferRequest
	if err := json.Unmarshal(data, &transfer); err != nil {
		return nil, err
	}
	return &transfer, nil
}

// QueryAllTransfers returns all transfer requests using CouchDB rich query.
func (s *TransferService) QueryAllTransfers(ctx contractapi.TransactionContextInterface) ([]*models.TransferRequest, error) {
	query := fmt.Sprintf(`{"selector":{"docType":"%s"}}`, utils.DocTypeTransfer)
	iter, err := ctx.GetStub().GetQueryResult(query)
	if err != nil {
		return nil, fmt.Errorf("couchdb query failed: %w", err)
	}
	defer iter.Close()

	var transfers []*models.TransferRequest
	for iter.HasNext() {
		resp, err := iter.Next()
		if err != nil {
			return nil, err
		}
		var tr models.TransferRequest
		if err := json.Unmarshal(resp.Value, &tr); err != nil {
			return nil, err
		}
		transfers = append(transfers, &tr)
	}
	return transfers, nil
}
