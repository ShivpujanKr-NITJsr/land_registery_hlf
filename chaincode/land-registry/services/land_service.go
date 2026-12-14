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

// LandService encapsulates land asset creation, tokenization, ownership hierarchy, listing, and queries on CouchDB.
type LandService struct{}

// NewLandService creates a new LandService instance.
func NewLandService() *LandService {
	return &LandService{}
}

// CreateLandAndMintTokens registers a real-world land asset with co-owner hierarchy and historical owners,
// minting LandToken balances for every owner in currentOwners[]. Restricted strictly to StateGovMSP.
func (s *LandService) CreateLandAndMintTokens(
	ctx contractapi.TransactionContextInterface,
	input models.CreateLandInput,
) (*models.Land, error) {
	if err := RequireStateGovMSP(ctx); err != nil {
		return nil, err
	}

	if err := utils.RequireNonEmpty("landId", input.LandID); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("parcelNumber", input.ParcelNumber); err != nil {
		return nil, err
	}
	if err := utils.RequireNonEmpty("location", input.Location); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveFloat64("areaSqFt", input.AreaSqFt); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveFloat64("valuation", input.Valuation); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveFloat64("pricePerToken", input.PricePerToken); err != nil {
		return nil, err
	}
	if err := utils.RequirePositiveInt64("totalTokens", input.TotalTokens); err != nil {
		return nil, err
	}

	landKey := utils.LandKey(input.LandID)
	existing, err := ctx.GetStub().GetState(landKey)
	if err != nil {
		return nil, fmt.Errorf("failed to read state for land %s: %w", input.LandID, err)
	}
	if existing != nil {
		return nil, fmt.Errorf("land %s already exists", input.LandID)
	}

	now, err := utils.GetTxTimestampRFC3339(ctx)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = fmt.Sprintf("Parcel %s", input.ParcelNumber)
	}
	areaUnit := strings.TrimSpace(input.AreaUnit)
	if areaUnit == "" {
		areaUnit = "SQ_FT"
	}
	landType := strings.TrimSpace(input.LandType)
	if landType == "" {
		landType = "RESIDENTIAL"
	}
	encumbrance := strings.TrimSpace(input.EncumbranceStatus)
	if encumbrance == "" {
		encumbrance = "CLEAR"
	}

	// Build CurrentOwners[] hierarchy
	currentOwners := make([]models.CurrentOwnerShare, 0)
	if len(input.CurrentOwners) == 0 {
		if err := utils.RequireNonEmpty("ownerId", input.OwnerID); err != nil {
			return nil, err
		}
		ownerName := strings.TrimSpace(input.OwnerName)
		if ownerName == "" {
			ownerName = input.OwnerID
		}
		currentOwners = append(currentOwners, models.CurrentOwnerShare{
			OwnerID:      input.OwnerID,
			OwnerName:    ownerName,
			Relation:     "SELF",
			Tokens:       input.TotalTokens,
			SharePercent: 100.0,
			DeedNumber:   input.DeedNumber,
			AcquiredAt:   now,
		})
	} else {
		var sumTokens int64
		seen := make(map[string]bool)
		for _, co := range input.CurrentOwners {
			if err := utils.RequireNonEmpty("currentOwner.ownerId", co.OwnerID); err != nil {
				return nil, err
			}
			if seen[co.OwnerID] {
				return nil, fmt.Errorf("duplicate ownerId %q in currentOwners", co.OwnerID)
			}
			seen[co.OwnerID] = true
			if err := utils.RequirePositiveInt64("currentOwner.tokens", co.Tokens); err != nil {
				return nil, err
			}
			sumTokens += co.Tokens

			name := strings.TrimSpace(co.OwnerName)
			if name == "" {
				name = co.OwnerID
			}
			rel := strings.TrimSpace(co.Relation)
			if rel == "" {
				rel = "JOINT_HOLDER"
			}
			acq := strings.TrimSpace(co.AcquiredAt)
			if acq == "" {
				acq = now
			}
			deed := strings.TrimSpace(co.DeedNumber)
			if deed == "" {
				deed = input.DeedNumber
			}
			pct := math.Round((float64(co.Tokens)*100.0/float64(input.TotalTokens))*100) / 100
			currentOwners = append(currentOwners, models.CurrentOwnerShare{
				OwnerID:       co.OwnerID,
				OwnerName:     name,
				Relation:      rel,
				ParentOwnerID: co.ParentOwnerID,
				Tokens:        co.Tokens,
				SharePercent:  pct,
				DeedNumber:    deed,
				AcquiredAt:    acq,
			})
		}
		if sumTokens != input.TotalTokens {
			return nil, fmt.Errorf("sum of currentOwners tokens (%d) must equal totalTokens (%d)", sumTokens, input.TotalTokens)
		}
	}

	// Pick primary owner (highest token share)
	primaryOwner := currentOwners[0]
	for _, co := range currentOwners {
		if co.Tokens > primaryOwner.Tokens {
			primaryOwner = co
		}
	}

	previousOwners := input.PreviousOwners
	if previousOwners == nil {
		previousOwners = []models.OwnershipHistoryRecord{}
	}

	tokenSymbol := fmt.Sprintf("LND-%s", strings.ToUpper(strings.ReplaceAll(input.ParcelNumber, " ", "")))
	land := &models.Land{
		DocType:           utils.DocTypeLand,
		LandID:            input.LandID,
		ParcelNumber:      input.ParcelNumber,
		SurveyNumber:      input.SurveyNumber,
		KhataNumber:       input.KhataNumber,
		KhesraNumber:      input.KhesraNumber,
		DeedNumber:        input.DeedNumber,
		RegistryOffice:    input.RegistryOffice,
		LandType:          landType,
		Title:             title,
		Location:          input.Location,
		Circle:            input.Circle,
		District:          input.District,
		State:             input.State,
		PinCode:           input.PinCode,
		AreaSqFt:          input.AreaSqFt,
		AreaUnit:          areaUnit,
		Boundaries:        input.Boundaries,
		EncumbranceStatus: encumbrance,
		DocumentHash:      input.DocumentHash,
		Valuation:         input.Valuation,
		PricePerToken:     input.PricePerToken,
		TotalTokens:       input.TotalTokens,
		AvailableTokens:   input.TotalTokens,
		TokenSymbol:       tokenSymbol,
		OwnerID:           primaryOwner.OwnerID,
		OwnerName:         primaryOwner.OwnerName,
		CurrentOwners:     currentOwners,
		PreviousOwners:    previousOwners,
		Status:            utils.LandStatusListed,
		CreatedByOrg:      utils.StateGovMSP,
		VerifiedByState:   true,
		VerifiedByOp:      false,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	landBytes, err := json.Marshal(land)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal land: %w", err)
	}
	if err := ctx.GetStub().PutState(landKey, landBytes); err != nil {
		return nil, fmt.Errorf("failed to store land: %w", err)
	}
	log.Printf("[CC-FLOW] [LandService.CreateLandAndMintTokens] PutState(%s) | owners=%d | prevOwners=%d | totalTokens=%d",
		landKey, len(currentOwners), len(previousOwners), input.TotalTokens)

	// Mint LandToken balances for every current owner in the hierarchy
	mintedTokens := make([]*models.LandToken, 0, len(currentOwners))
	for _, co := range currentOwners {
		tokenKey := utils.TokenKey(input.LandID, co.OwnerID)
		token := &models.LandToken{
			DocType:       utils.DocTypeLandToken,
			TokenID:       tokenKey,
			LandID:        input.LandID,
			TokenSymbol:   tokenSymbol,
			OwnerID:       co.OwnerID,
			OwnerName:     co.OwnerName,
			Balance:       co.Tokens,
			LockedBalance: 0,
			Status:        utils.TokenStatusActive,
			UpdatedAt:     now,
		}
		tokenBytes, err := json.Marshal(token)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal land token: %w", err)
		}
		if err := ctx.GetStub().PutState(tokenKey, tokenBytes); err != nil {
			return nil, fmt.Errorf("failed to store land token: %w", err)
		}
		log.Printf("[CC-FLOW] [LandService.CreateLandAndMintTokens] PutState(%s) minted balance=%d for %s", tokenKey, co.Tokens, co.OwnerID)
		mintedTokens = append(mintedTokens, token)
	}

	eventPayload, _ := json.Marshal(map[string]interface{}{
		"land":   land,
		"token":  mintedTokens[0],
		"tokens": mintedTokens,
		"txId":   ctx.GetStub().GetTxID(),
	})
	if err := ctx.GetStub().SetEvent(utils.EventLandCreated, eventPayload); err != nil {
		return nil, fmt.Errorf("failed to emit %s event: %w", utils.EventLandCreated, err)
	}
	log.Printf("[CC-FLOW] [LandService.CreateLandAndMintTokens] SetEvent(%s) tx=%s", utils.EventLandCreated, ctx.GetStub().GetTxID())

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
	if land.CurrentOwners == nil {
		land.CurrentOwners = []models.CurrentOwnerShare{}
	}
	if land.PreviousOwners == nil {
		land.PreviousOwners = []models.OwnershipHistoryRecord{}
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
		if land.CurrentOwners == nil {
			land.CurrentOwners = []models.CurrentOwnerShare{}
		}
		if land.PreviousOwners == nil {
			land.PreviousOwners = []models.OwnershipHistoryRecord{}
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
