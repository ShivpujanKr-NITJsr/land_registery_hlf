package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/land-registry/operator-service/internal/blockchain"
	"github.com/land-registry/operator-service/internal/config"
	"github.com/land-registry/operator-service/internal/middleware"
	"github.com/land-registry/operator-service/internal/model"
	"github.com/land-registry/operator-service/internal/repository"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type OperatorService struct {
	cfg        *config.Config
	repo       *repository.OperatorRepository
	gw         blockchain.GatewayClient
	keydb      *redis.Client
	httpClient *http.Client
}

func NewOperatorService(cfg *config.Config, repo *repository.OperatorRepository, gw blockchain.GatewayClient, keydb *redis.Client) *OperatorService {
	return &OperatorService{
		cfg:        cfg,
		repo:       repo,
		gw:         gw,
		keydb:      keydb,
		httpClient: &http.Client{Timeout: cfg.HTTPTimeout},
	}
}

func (s *OperatorService) SeedDefaultAdmin(ctx context.Context) error {
	hash, err := bcrypt.GenerateFromPassword([]byte("Operator@123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.EnsureSeedAdmin(ctx, "OP-ADMIN-01", "Chief Land Operator", "operator@landop.com", string(hash), "LOP-9001")
}

func (s *OperatorService) Login(ctx context.Context, req model.LoginRequest) (*model.OperatorAdmin, string, error) {
	admin, err := s.repo.GetAdminByEmail(ctx, req.Email)
	if err != nil {
		return nil, "", err
	}
	if admin == nil {
		return nil, "", fmt.Errorf("invalid operator admin credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return nil, "", fmt.Errorf("invalid operator admin credentials")
	}

	claims := middleware.Claims{
		AdminID:  admin.ID,
		Email:    admin.Email,
		Username: admin.Username,
		Role:     "OPERATOR_ADMIN",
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
	log.Printf("[FLOW] [OPERATOR] POST /api/v1/auth/login -> LandOperator Admin logged in: %s", admin.Email)
	return admin, tokenStr, nil
}

func (s *OperatorService) ReceiveStateApprovedTransfer(ctx context.Context, tr model.OperatorTransferItem) error {
	tr.Status = "STATE_APPROVED"
	log.Printf("[FLOW] [OPERATOR] POST /api/v1/internal/transfers/state-approved -> Queued %s (%d tokens of %s) for operator execution", tr.TransferID, tr.TokenAmount, tr.LandID)
	return s.repo.UpsertTransfer(ctx, &tr)
}

func (s *OperatorService) ListTransfers(ctx context.Context) ([]model.OperatorTransferItem, error) {
	list, err := s.repo.ListTransfers(ctx)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []model.OperatorTransferItem{}
	}
	return list, nil
}

func (s *OperatorService) ListLands(ctx context.Context) ([]json.RawMessage, error) {
	if s.gw.Enabled() {
		raw, err := s.gw.Evaluate(ctx, "OperatorContract:GetAllLands")
		if err == nil && len(raw) > 0 {
			var out []json.RawMessage
			if json.Unmarshal(raw, &out) == nil {
				return out, nil
			}
		}
	}
	return []json.RawMessage{}, nil
}

// VerifyAndExecuteTransfer invokes OperatorContract:VerifyAndTransferTokens on Hyperledger Fabric.
// Endorsement requires both StateGovMSP and LandOperatorMSP peers, Raft creates block, and both peers commit.
func (s *OperatorService) VerifyAndExecuteTransfer(ctx context.Context, transferID, adminID, remarks string) (*model.OperatorTransferItem, error) {
	tr, err := s.repo.GetTransferByID(ctx, transferID)
	if err != nil {
		return nil, err
	}
	if tr == nil {
		return nil, fmt.Errorf("transfer %s not found in operator queue", transferID)
	}
	if tr.Status != "STATE_APPROVED" {
		return nil, fmt.Errorf("transfer %s must be STATE_APPROVED (current: %s)", transferID, tr.Status)
	}

	if s.gw.Enabled() {
		raw, txID, err := s.gw.Submit(ctx, "OperatorContract:VerifyAndTransferTokens", transferID, adminID, remarks)
		if err != nil {
			return nil, fmt.Errorf("fabric OperatorContract:VerifyAndTransferTokens failed: %w", err)
		}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, tr)
		}
		tr.TxID = txID
	}

	tr.Status = "COMPLETED"
	tr.OperatorApprovedBy = adminID
	tr.Remarks = remarks
	if tr.PaymentID != "" {
		if err := s.settleEscrow(ctx, "/api/v1/payments/escrow/release", tr.TransferID, "Settled after Fabric token commit "+tr.TxID); err != nil {
			return nil, fmt.Errorf("tokens transferred on ledger, but payment escrow release failed: %w", err)
		}
		tr.PaymentStatus = "SETTLED"
	}
	if err := s.repo.UpsertTransfer(ctx, tr); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [DB] OperatorRepo.UpsertTransfer(%s, status=COMPLETED) saved to operator-mariadb", transferID)

	if s.keydb != nil {
		_ = s.keydb.Del(ctx, "lands:all", "land:"+tr.LandID, "tokens:owner:"+tr.FromOwnerID, "tokens:owner:"+tr.ToOwnerID).Err()
		log.Printf("[FLOW] [CACHE] operator-service cleared KeyDB keys (lands:all, land:%s, tokens:owner:%s, tokens:owner:%s)", tr.LandID, tr.FromOwnerID, tr.ToOwnerID)
	}

	log.Printf("[FLOW] [OPERATOR] POST /api/v1/transfers/%s/execute -> Operator (%s) committed %d tokens (%s -> %s) on both peers & released $%.2f to seller | Tx=%s",
		transferID, adminID, tr.TokenAmount, tr.FromOwnerID, tr.ToOwnerID, tr.TotalPrice, tr.TxID)
	s.notifyCustomerSync(ctx, "TransferUpdated", tr)
	return tr, nil
}

func (s *OperatorService) RejectTransfer(ctx context.Context, transferID, adminID, remarks string) (*model.OperatorTransferItem, error) {
	tr, err := s.repo.GetTransferByID(ctx, transferID)
	if err != nil {
		return nil, err
	}
	if tr == nil {
		return nil, fmt.Errorf("transfer %s not found", transferID)
	}
	if s.gw.Enabled() {
		_, txID, err := s.gw.Submit(ctx, "OperatorContract:RejectTransfer", transferID, adminID, remarks)
		if err != nil {
			return nil, fmt.Errorf("fabric OperatorContract:RejectTransfer failed: %w", err)
		}
		tr.TxID = txID
	}
	tr.Status = "REJECTED"
	tr.OperatorApprovedBy = adminID
	tr.Remarks = remarks
	if tr.PaymentID != "" {
		_ = s.settleEscrow(ctx, "/api/v1/payments/escrow/refund", tr.TransferID, "Refunded after Operator rejection: "+remarks)
		tr.PaymentStatus = "REFUNDED"
	}
	if err := s.repo.UpsertTransfer(ctx, tr); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [OPERATOR] POST /api/v1/transfers/%s/reject -> Operator (%s) rejected -> tokens unlocked & buyer refunded | Tx=%s", transferID, adminID, tr.TxID)
	s.notifyCustomerSync(ctx, "TransferUpdated", tr)
	return tr, nil
}

func (s *OperatorService) settleEscrow(ctx context.Context, path, transferID, remarks string) error {
	body, _ := json.Marshal(map[string]string{
		"transferId": transferID,
		"remarks":    remarks,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.PaymentServiceURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-API-Key", s.cfg.InternalAPIKey)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("payment-service returned %d", resp.StatusCode)
	}
	return nil
}

func (s *OperatorService) VerifyLandRecord(ctx context.Context, landID, adminID, remarks string) (*model.LandVerification, error) {
	verID := "VER-" + uuid.NewString()[:8]
	txID := ""
	if s.gw.Enabled() {
		_, id, err := s.gw.Submit(ctx, "OperatorContract:VerifyLandRecord", verID, landID, adminID, remarks)
		if err != nil {
			return nil, fmt.Errorf("fabric OperatorContract:VerifyLandRecord failed: %w", err)
		}
		txID = id
	}
	v := &model.LandVerification{
		VerificationID: verID,
		LandID:         landID,
		VerifiedBy:     adminID,
		Status:         "VERIFIED",
		Remarks:        remarks,
		TxID:           txID,
		VerifiedAt:     time.Now().UTC(),
	}
	if err := s.repo.InsertVerification(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

// AttemptCreateLand demonstrates that OperatorContract enforces StateGovMSP-only creation on chaincode.
func (s *OperatorService) AttemptCreateLand(ctx context.Context) error {
	if !s.gw.Enabled() {
		return fmt.Errorf("unauthorized MSP \"LandOperatorMSP\": land creation is enabled for StateGovMSP only")
	}
	payload, _ := json.Marshal(map[string]interface{}{
		"landId": "LAND-TEST", "parcelNumber": "P-0", "title": "Test",
		"location": "Loc", "areaSqFt": 100, "valuation": 100, "pricePerToken": 10,
		"totalTokens": 10, "ownerId": "OP", "ownerName": "OP",
	})
	_, _, err := s.gw.Submit(ctx, "OperatorContract:CreateLand", string(payload))
	return err
}

func (s *OperatorService) ListLedgerEvents(ctx context.Context) ([]model.LedgerEvent, error) {
	events, err := s.repo.ListLedgerEvents(ctx)
	if err != nil {
		return nil, err
	}
	if events == nil {
		events = []model.LedgerEvent{}
	}
	return events, nil
}

func (s *OperatorService) notifyCustomerSync(ctx context.Context, eventType string, data interface{}) {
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
