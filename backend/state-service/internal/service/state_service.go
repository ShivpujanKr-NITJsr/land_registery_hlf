package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/land-registry/state-service/internal/blockchain"
	"github.com/land-registry/state-service/internal/config"
	"github.com/land-registry/state-service/internal/middleware"
	"github.com/land-registry/state-service/internal/model"
	"github.com/land-registry/state-service/internal/repository"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type StateService struct {
	cfg        *config.Config
	repo       *repository.StateRepository
	gw         blockchain.GatewayClient
	keydb      *redis.Client
	httpClient *http.Client
}

func NewStateService(cfg *config.Config, repo *repository.StateRepository, gw blockchain.GatewayClient, keydb *redis.Client) *StateService {
	return &StateService{
		cfg:        cfg,
		repo:       repo,
		gw:         gw,
		keydb:      keydb,
		httpClient: &http.Client{Timeout: cfg.HTTPTimeout},
	}
}

func (s *StateService) SeedDefaultAdmin(ctx context.Context) error {
	hash, err := bcrypt.GenerateFromPassword([]byte("Admin@123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.EnsureSeedAdmin(ctx, "STATE-ADMIN-01", "State Revenue Officer", "stateadmin@gov.land", string(hash), "SGOV-001")
}

func (s *StateService) Login(ctx context.Context, req model.LoginRequest) (*model.StateAdmin, string, error) {
	admin, err := s.repo.GetAdminByEmail(ctx, req.Email)
	if err != nil {
		return nil, "", err
	}
	if admin == nil {
		return nil, "", fmt.Errorf("invalid state admin credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return nil, "", fmt.Errorf("invalid state admin credentials")
	}

	claims := middleware.Claims{
		AdminID:  admin.ID,
		Email:    admin.Email,
		Username: admin.Username,
		Role:     "STATE_ADMIN",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := tok.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return nil, "", err
	}
	log.Printf("[FLOW] [STATE] POST /api/v1/auth/login -> StateGov Admin logged in: %s", admin.Email)
	return admin, tokenStr, nil
}

// CreateLand registers a new real-world land asset (with currentOwners[] hierarchy & previousOwners[] history)
// and mints tokens via StateContract:CreateLand (StateGovMSP only).
func (s *StateService) CreateLand(ctx context.Context, adminID string, input model.CreateLandInput) (*model.Land, error) {
	landID := "LAND-" + uuid.NewString()[:8]
	ccPayload := map[string]interface{}{
		"landId":            landID,
		"parcelNumber":      input.ParcelNumber,
		"surveyNumber":      input.SurveyNumber,
		"khataNumber":       input.KhataNumber,
		"khesraNumber":      input.KhesraNumber,
		"deedNumber":        input.DeedNumber,
		"registryOffice":    input.RegistryOffice,
		"landType":          input.LandType,
		"title":             input.Title,
		"location":          input.Location,
		"circle":            input.Circle,
		"district":          input.District,
		"state":             input.State,
		"pinCode":           input.PinCode,
		"areaSqFt":          input.AreaSqFt,
		"areaUnit":          input.AreaUnit,
		"boundaries":        input.Boundaries,
		"encumbranceStatus": input.EncumbranceStatus,
		"documentHash":      input.DocumentHash,
		"valuation":         input.Valuation,
		"pricePerToken":     input.PricePerToken,
		"totalTokens":       input.TotalTokens,
		"ownerId":           input.OwnerID,
		"ownerName":         input.OwnerName,
		"currentOwners":     input.CurrentOwners,
		"previousOwners":    input.PreviousOwners,
	}
	ccBytes, _ := json.Marshal(ccPayload)

	land := &model.Land{
		LandID:            landID,
		ParcelNumber:      input.ParcelNumber,
		SurveyNumber:      input.SurveyNumber,
		KhataNumber:       input.KhataNumber,
		KhesraNumber:      input.KhesraNumber,
		DeedNumber:        input.DeedNumber,
		RegistryOffice:    input.RegistryOffice,
		LandType:          input.LandType,
		Title:             input.Title,
		Location:          input.Location,
		Circle:            input.Circle,
		District:          input.District,
		State:             input.State,
		PinCode:           input.PinCode,
		AreaSqFt:          input.AreaSqFt,
		AreaUnit:          input.AreaUnit,
		Boundaries:        input.Boundaries,
		EncumbranceStatus: input.EncumbranceStatus,
		DocumentHash:      input.DocumentHash,
		Valuation:         input.Valuation,
		PricePerToken:     input.PricePerToken,
		TotalTokens:       input.TotalTokens,
		AvailableTokens:   input.TotalTokens,
		TokenSymbol:       "LND-" + input.ParcelNumber,
		OwnerID:           input.OwnerID,
		OwnerName:         input.OwnerName,
		CurrentOwners:     input.CurrentOwners,
		PreviousOwners:    input.PreviousOwners,
		Status:            "LISTED_FOR_SALE",
		CreatedBy:         adminID,
	}

	if s.gw.Enabled() {
		raw, txID, err := s.gw.Submit(ctx, "StateContract:CreateLand", string(ccBytes))
		if err != nil {
			return nil, fmt.Errorf("fabric StateContract:CreateLand failed: %w", err)
		}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, land)
		}
		land.TxID = txID
		land.CreatedBy = adminID
	}

	if err := s.repo.UpsertLand(ctx, land); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [DB] StateRepo.UpsertLand(%s) saved to state-mariadb", land.LandID)

	if s.keydb != nil {
		keys := []string{"lands:all", "land:" + land.LandID, "tokens:owner:" + land.OwnerID}
		for _, co := range land.CurrentOwners {
			keys = append(keys, "tokens:owner:"+co.OwnerID)
		}
		_ = s.keydb.Del(ctx, keys...).Err()
	}

	log.Printf("[FLOW] [STATE] POST /api/v1/lands -> Created land %s (%s) with %d tokens across %d co-owner(s) | Tx=%s",
		land.LandID, land.TokenSymbol, land.TotalTokens, len(land.CurrentOwners), land.TxID)
	s.notifyCustomerSync(ctx, "LandCreated", land)
	return land, nil
}

func (s *StateService) ListLands(ctx context.Context) ([]model.Land, error) {
	lands, err := s.repo.ListLands(ctx)
	if err != nil {
		return nil, err
	}
	if lands == nil {
		lands = []model.Land{}
	}
	return lands, nil
}

func (s *StateService) ListLandForSale(ctx context.Context, landID, ownerID string, tokenAmount int64, pricePerToken float64) error {
	if s.gw.Enabled() {
		_, _, err := s.gw.Submit(ctx, "StateContract:ListLandForSale",
			landID, ownerID, strconv.FormatInt(tokenAmount, 10), strconv.FormatFloat(pricePerToken, 'f', 2, 64),
		)
		if err != nil {
			return fmt.Errorf("fabric StateContract:ListLandForSale failed: %w", err)
		}
	}
	if s.keydb != nil {
		_ = s.keydb.Del(ctx, "lands:all", "land:"+landID).Err()
	}
	return nil
}

// InitiateTransferFromCustomer receives a customer buy/sell initiation, persists in state_db,
// and submits StateContract:InitiateTransfer to Hyperledger Fabric.
func (s *StateService) InitiateTransferFromCustomer(ctx context.Context, tr model.TransferReview) (*model.TransferReview, error) {
	if s.gw.Enabled() {
		raw, txID, err := s.gw.Submit(ctx, "StateContract:InitiateTransfer",
			tr.TransferID,
			tr.LandID,
			tr.FromOwnerID,
			tr.ToOwnerID,
			tr.ToOwnerName,
			strconv.FormatInt(tr.TokenAmount, 10),
			strconv.FormatFloat(tr.TotalPrice, 'f', 2, 64),
			tr.RequestType,
			tr.PaymentID,
			tr.ToRelation,
			tr.ToParentOwnerID,
			tr.DeedNumber,
		)
		if err != nil {
			return nil, fmt.Errorf("fabric StateContract:InitiateTransfer failed: %w", err)
		}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &tr)
		}
		tr.TxID = txID
	} else {
		tr.Status = "INITIATED"
	}

	if err := s.repo.UpsertTransferReview(ctx, &tr); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [STATE] POST /api/v1/internal/transfers/initiate -> Locked %d tokens for %s (%s -> %s) on Fabric | Tx=%s", tr.TokenAmount, tr.TransferID, tr.FromOwnerID, tr.ToOwnerID, tr.TxID)
	return &tr, nil
}

func (s *StateService) ListTransfers(ctx context.Context) ([]model.TransferReview, error) {
	list, err := s.repo.ListTransfers(ctx)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []model.TransferReview{}
	}
	return list, nil
}

// ApproveTransfer approves the transfer at StateGov level and forwards it to Operator Go Backend.
func (s *StateService) ApproveTransfer(ctx context.Context, transferID, adminID, remarks string) (*model.TransferReview, error) {
	tr, err := s.repo.GetTransferByID(ctx, transferID)
	if err != nil {
		return nil, err
	}
	if tr == nil {
		return nil, fmt.Errorf("transfer %s not found in state database", transferID)
	}
	if tr.Status != "INITIATED" {
		return nil, fmt.Errorf("transfer %s is not in INITIATED status (current: %s)", transferID, tr.Status)
	}

	if s.gw.Enabled() {
		raw, txID, err := s.gw.Submit(ctx, "StateContract:ApproveTransfer", transferID, adminID, remarks)
		if err != nil {
			return nil, fmt.Errorf("fabric StateContract:ApproveTransfer failed: %w", err)
		}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, tr)
		}
		tr.TxID = txID
	}

	tr.Status = "STATE_APPROVED"
	tr.ReviewedBy = adminID
	tr.Remarks = remarks
	if err := s.repo.UpsertTransferReview(ctx, tr); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [DB] StateRepo.UpsertTransferReview(%s, status=STATE_APPROVED) saved to state-mariadb", transferID)

	// Forward to Operator Go Backend (State Government Go Backend -> Operator Go Backend)
	log.Printf("[FLOW] [HTTP] state-service -> POST operator-service/api/v1/internal/transfers/state-approved (%s)", transferID)
	if err := s.forwardToOperator(ctx, tr); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [STATE] POST /api/v1/transfers/%s/approve -> StateAdmin (%s) approved -> forwarded to Operator | Tx=%s", transferID, adminID, tr.TxID)

	s.notifyCustomerSync(ctx, "TransferUpdated", tr)
	return tr, nil
}

func (s *StateService) RejectTransfer(ctx context.Context, transferID, adminID, remarks string) (*model.TransferReview, error) {
	tr, err := s.repo.GetTransferByID(ctx, transferID)
	if err != nil {
		return nil, err
	}
	if tr == nil {
		return nil, fmt.Errorf("transfer %s not found", transferID)
	}
	if s.gw.Enabled() {
		_, txID, err := s.gw.Submit(ctx, "StateContract:RejectTransfer", transferID, adminID, remarks)
		if err != nil {
			return nil, fmt.Errorf("fabric StateContract:RejectTransfer failed: %w", err)
		}
		tr.TxID = txID
	}
	tr.Status = "REJECTED"
	tr.ReviewedBy = adminID
	tr.Remarks = remarks
	if tr.PaymentID != "" {
		s.refundEscrow(ctx, tr.TransferID, "Rejected by StateGov: "+remarks)
		tr.PaymentStatus = "REFUNDED"
	}
	if err := s.repo.UpsertTransferReview(ctx, tr); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [STATE] POST /api/v1/transfers/%s/reject -> StateAdmin (%s) rejected -> tokens unlocked & buyer refunded | Tx=%s", transferID, adminID, tr.TxID)
	s.notifyCustomerSync(ctx, "TransferUpdated", tr)
	return tr, nil
}

func (s *StateService) refundEscrow(ctx context.Context, transferID, remarks string) {
	body, _ := json.Marshal(map[string]string{
		"transferId": transferID,
		"remarks":    remarks,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.PaymentServiceURL+"/api/v1/payments/escrow/refund", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-API-Key", s.cfg.InternalAPIKey)
	resp, err := s.httpClient.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}

func (s *StateService) forwardToOperator(ctx context.Context, tr *model.TransferReview) error {
	payload, _ := json.Marshal(tr)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.OperatorServiceURL+"/api/v1/internal/transfers/state-approved", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-API-Key", s.cfg.InternalAPIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to forward approved transfer to operator-service: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("operator-service rejected forwarded transfer: %s", string(b))
	}
	return nil
}

func (s *StateService) notifyCustomerSync(ctx context.Context, eventType string, data interface{}) {
	raw, _ := json.Marshal(data)
	body, _ := json.Marshal(map[string]interface{}{
		"eventType": eventType,
		"payload":   json.RawMessage(raw),
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.CustomerServiceURL+"/api/v1/internal/sync", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-API-Key", s.cfg.InternalAPIKey)
	resp, err := s.httpClient.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}
