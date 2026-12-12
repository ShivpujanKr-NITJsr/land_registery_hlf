package services

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/land-registry/chaincode/models"
	"github.com/land-registry/chaincode/utils"
)

// LandService encapsulates land asset creation, tokenization, listing, and queries on CouchDB.
type LandService struct{}

// NewLandService creates a new LandService instance.
func NewLandService() *LandService {
	return &LandService{}
}

// CreateLandAndMintTokens registers a new land asset and mints its total supply of land tokens.
// Land creation is strictly restricted to StateGovMSP.
func (s *LandService) CreateLandAndMintTokens(
	ctx contractapi.TransactionContextInterface,
	landID, parcelNumber, surveyNumber, title, location, district, state string,
	areaSqFt, valuation, pricePerToken float64,
	totalTokens int64,
	ownerID, ownerName string,
) (*models.Land, error) {
	if err := RequireStateGovMSP(ctx); err != nil {
		return nil, err
	}

	if err := utils.RequireNonEmpty("landId", landID); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("parcelNumber", parcelNumber); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("location", location); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("ownerId", ownerID); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveFloat64("areaSqFt", areaSqFt); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveFloat64("valuation", valuation); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveFloat64("pricePerToken", pricePerToken); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveInt64("totalTokens", totalTokens); err != nil {
		return nil, err
	}

	landKey := utils.LandKey(landID)
	existing, err := ctx.GetStub().GetState(landKey)
	if err != nil {
		return nil, fmt.Errorf("failed to read state for land %s: %w", landID, err)
	}
	if existing != nil {
		return nil, fmt.Errorf("land %s already exists", landID)
	}

	now, err := utils.GetTxTimestampRFC3339(ctx)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(title) == "" {
		title = fmt.Sprintf("Parcel %s", parcelNumber)
	}
	if strings.TrimSpace(ownerName) == "" {
		ownerName = ownerID
	}

	tokenSymbol := fmt.Sprintf("LND-%s", strings.ToUpper(strings.ReplaceAll(parcelNumber, " ", "")))
	land := &models.Land{
		DocType:         utils.DocTypeLand,
		LandID:          landID,
		ParcelNumber:    parcelNumber,
		SurveyNumber:    surveyNumber,
		Title:           title,
		Location:        location,
		District:        district,
		State:           state,
		AreaSqFt:        areaSqFt,
		Valuation:       valuation,
		PricePerToken:   pricePerToken,
		TotalTokens:     totalTokens,
		AvailableTokens: totalTokens,
		TokenSymbol:     tokenSymbol,
		OwnerID:         ownerID,
		OwnerName:       ownerName,
		Status:          utils.LandStatusListed,
		CreatedByOrg:    utils.StateGovMSP,
		VerifiedByState: true,
		VerifiedByOp:    false,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	landBytes, err := json.Marshal(land)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal land: %w", err)
	}
	if err := ctx.GetStub().PutState(landKey, landBytes); err != nil {
		return nil, fmt.Errorf("failed to store land: %w", err)
	}

	tokenKey := utils.TokenKey(landID, ownerID)
	token := &models.LandToken{
		DocType:       utils.DocTypeLandToken,
		TokenID:       tokenKey,
		LandID:        landID,
		TokenSymbol:   tokenSymbol,
		OwnerID:       ownerID,
		OwnerName:     ownerName,
		Balance:       totalTokens,
		LockedBalance: 0,
		Status:        utils.TokenStatusActive,
		UpdatedAt:     now,
	}

	tokenBytes, err := json.Marshal(token)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal initial land token: %w", err)
	}
	if err := ctx.GetStub().PutState(tokenKey, tokenBytes); err != nil {
		return nil, fmt.Errorf("failed to store initial land token: %w", err)
	}

	eventPayload, _ := json.Marshal(map[string]interface{}{
		"land":  land,
		"token": token,
		"txId":  ctx.GetStub().GetTxID(),
	})
	if err := ctx.GetStub().SetEvent(utils.EventLandCreated, eventPayload); err != nil {
		return nil, fmt.Errorf("failed to emit %s event: %w", utils.EventLandCreated, err)
	}

	return land, nil
}

// ListLandTokensForSale allows a token owner to list available land tokens on the marketplace.
func (s *LandService) ListLandTokensForSale(
	ctx contractapi.TransactionContextInterface,
	landID, ownerID string,
	tokenAmount int64,
	pricePerToken float64,
) (*models.Land, error) {
	if _, err := RequireAuthorizedOrg(ctx); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveInt64("tokenAmount", tokenAmount); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveFloat64("pricePerToken", pricePerToken); err != nil {
		return nil, err
	}

	land, err := s.GetLand(ctx, landID)
	if err != nil {
		return nil, err
	}

	token, err := s.GetTokenBalance(ctx, landID, ownerID)
	if err != nil {
		return nil, err
	}
	if token.Balance < tokenAmount {
		return nil, fmt.Errorf("insufficient active tokens: owner %s has %d, requested %d", ownerID, token.Balance, tokenAmount)
	}

	now, err := utils.GetTxTimestampRFC3339(ctx)
	if err != nil {
		return nil, err
	}

	land.PricePerToken = pricePerToken
	land.AvailableTokens += tokenAmount
	if land.AvailableTokens > land.TotalTokens {
		land.AvailableTokens = token.Balance
	}
	land.Status = utils.LandStatusListed
	land.UpdatedAt = now

	landBytes, err := json.Marshal(land)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(utils.LandKey(landID), landBytes); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(map[string]interface{}{
		"landId":        landID,
		"ownerId":       ownerID,
		"tokenAmount":   tokenAmount,
		"pricePerToken": pricePerToken,
		"txId":          ctx.GetStub().GetTxID(),
	})
	if err := ctx.GetStub().SetEvent(utils.EventLandListed, eventPayload); err != nil {
		return nil, err
	}

	return land, nil
}

// VerifyLand marks a land asset as verified by the invoking organization (StateGovMSP or LandOperatorMSP).
func (s *LandService) VerifyLand(
	ctx contractapi.TransactionContextInterface,
	verificationID, landID, verifierID, remarks string,
) (*models.VerificationRecord, error) {
	mspID, err := RequireAuthorizedOrg(ctx)
	if err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("verificationId", verificationID); err != nil {
		return nil, err
	}

	land, err := s.GetLand(ctx, landID)
	if err != nil {
		return nil, err
	}

	now, err := utils.GetTxTimestampRFC3339(ctx)
	if err != nil {
		return nil, err
	}

	if mspID == utils.StateGovMSP {
		land.VerifiedByState = true
	} else if mspID == utils.LandOperatorMSP {
		land.VerifiedByOp = true
	}
	land.UpdatedAt = now

	landBytes, err := json.Marshal(land)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(utils.LandKey(landID), landBytes); err != nil {
		return nil, err
	}

	record := &models.VerificationRecord{
		DocType:        utils.DocTypeVerification,
		VerificationID: verificationID,
		LandID:         landID,
		VerifiedByOrg:  mspID,
		VerifiedByID:   verifierID,
		Decision:       "VERIFIED",
		Remarks:        remarks,
		VerifiedAt:     now,
	}
	recBytes, err := json.Marshal(record)
	if err != nil {
		return nil, err
	}
	if err := ctx.GetStub().PutState(utils.VerificationKey(verificationID), recBytes); err != nil {
		return nil, err
	}

	eventPayload, _ := json.Marshal(record)
	if err := ctx.GetStub().SetEvent(utils.EventLandVerified, eventPayload); err != nil {
		return nil, err
	}

	return record, nil
}

// GetLand retrieves a land asset by ID.
func (s *LandService) GetLand(ctx contractapi.TransactionContextInterface, landID string) (*models.Land, error) {
	if err := utils.RequireNonEmpty("landId", landID); err != nil {
		return nil, err
	}
	data, err := ctx.GetStub().GetState(utils.LandKey(landID))
	if err != nil {
		return nil, fmt.Errorf("failed to read land %s: %w", landID, err)
	}
	if data == nil {
		return nil, fmt.Errorf("land %s not found", landID)
	}
	var land models.Land
	if err := json.Unmarshal(data, &land); err != nil {
		return nil, err
	}
	return &land, nil
}

// GetTokenBalance retrieves a customer's LandToken record for a specific land parcel.
func (s *LandService) GetTokenBalance(ctx contractapi.TransactionContextInterface, landID, ownerID string) (*models.LandToken, error) {
	data, err := ctx.GetStub().GetState(utils.TokenKey(landID, ownerID))
	if err != nil {
		return nil, fmt.Errorf("failed to read token balance: %w", err)
	}
	if data == nil {
		return nil, fmt.Errorf("token balance not found for land %s and owner %s", landID, ownerID)
	}
	var token models.LandToken
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

// QueryAllLands returns all land assets using a CouchDB rich selector query.
func (s *LandService) QueryAllLands(ctx contractapi.TransactionContextInterface) ([]*models.Land, error) {
	query := fmt.Sprintf(`{"selector":{"docType":"%s"}}`, utils.DocTypeLand)
	iter, err := ctx.GetStub().GetQueryResult(query)
	if err != nil {
		return nil, fmt.Errorf("couchdb query failed: %w", err)
	}
	defer iter.Close()

	var lands []*models.Land
	for iter.HasNext() {
		resp, err := iter.Next()
		if err != nil {
			return nil, err
		}
		var land models.Land
		if err := json.Unmarshal(resp.Value, &land); err != nil {
			return nil, err
		}
		lands = append(lands, &land)
	}
	return lands, nil
}

// QueryTokensByOwner returns all LandToken balances owned by a given ownerId via CouchDB.
func (s *LandService) QueryTokensByOwner(ctx contractapi.TransactionContextInterface, ownerID string) ([]*models.LandToken, error) {
	query := fmt.Sprintf(`{"selector":{"docType":"%s","ownerId":"%s"}}`, utils.DocTypeLandToken, ownerID)
	iter, err := ctx.GetStub().GetQueryResult(query)
	if err != nil {
		return nil, fmt.Errorf("couchdb query failed: %w", err)
	}
	defer iter.Close()

	var tokens []*models.LandToken
	for iter.HasNext() {
		resp, err := iter.Next()
		if err != nil {
			return nil, err
		}
		var tok models.LandToken
		if err := json.Unmarshal(resp.Value, &tok); err != nil {
			return nil, err
		}
		tokens = append(tokens, &tok)
	}
	return tokens, nil
}

// QueryTokensByLand returns all LandToken holders for a given landId via CouchDB.
func (s *LandService) QueryTokensByLand(ctx contractapi.TransactionContextInterface, landID string) ([]*models.LandToken, error) {
	query := fmt.Sprintf(`{"selector":{"docType":"%s","landId":"%s"}}`, utils.DocTypeLandToken, landID)
	iter, err := ctx.GetStub().GetQueryResult(query)
	if err != nil {
		return nil, fmt.Errorf("couchdb query failed: %w", err)
	}
	defer iter.Close()

	var tokens []*models.LandToken
	for iter.HasNext() {
		resp, err := iter.Next()
		if err != nil {
			return nil, err
		}
		var tok models.LandToken
		if err := json.Unmarshal(resp.Value, &tok); err != nil {
			return nil, err
		}
		tokens = append(tokens, &tok)
	}
	return tokens, nil
}

// QueryVerificationsByLand returns all verification records for a land parcel via CouchDB.
func (s *LandService) QueryVerificationsByLand(ctx contractapi.TransactionContextInterface, landID string) ([]*models.VerificationRecord, error) {
	query := fmt.Sprintf(`{"selector":{"docType":"%s","landId":"%s"}}`, utils.DocTypeVerification, landID)
	iter, err := ctx.GetStub().GetQueryResult(query)
	if err != nil {
		return nil, fmt.Errorf("couchdb query failed: %w", err)
	}
	defer iter.Close()

	var records []*models.VerificationRecord
	for iter.HasNext() {
		resp, err := iter.Next()
		if err != nil {
			return nil, err
		}
		var rec models.VerificationRecord
		if err := json.Unmarshal(resp.Value, &rec); err != nil {
			return nil, err
		}
		records = append(records, &rec)
	}
	return records, nil
}
