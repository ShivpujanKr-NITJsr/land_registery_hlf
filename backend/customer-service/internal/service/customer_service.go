package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/land-registry/customer-service/internal/blockchain"
	"github.com/land-registry/customer-service/internal/cache"
	"github.com/land-registry/customer-service/internal/config"
	"github.com/land-registry/customer-service/internal/middleware"
	"github.com/land-registry/customer-service/internal/model"
	"github.com/land-registry/customer-service/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type CustomerService struct {
	cfg        *config.Config
	repo       *repository.CustomerRepository
	keydb      *cache.KeyDBClient
	gw         blockchain.GatewayClient
	httpClient *http.Client
}

func NewCustomerService(cfg *config.Config, repo *repository.CustomerRepository, keydb *cache.KeyDBClient, gw blockchain.GatewayClient) *CustomerService {
	return &CustomerService{
		cfg:        cfg,
		repo:       repo,
		keydb:      keydb,
		gw:         gw,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *CustomerService) Register(ctx context.Context, req model.RegisterRequest) (*model.Customer, string, error) {
	existing, err := s.repo.GetCustomerByEmail(ctx, req.Email)
	if err != nil {
		return nil, "", err
	}
	if existing != nil {
		return nil, "", fmt.Errorf("customer with email %s already exists", req.Email)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	customer := &model.Customer{
		ID:           "CUST-" + uuid.NewString()[:8],
		FullName:     req.FullName,
		Email:        req.Email,
		PasswordHash: string(hash),
		Phone:        req.Phone,
		KYCStatus:    "VERIFIED",
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.repo.CreateCustomer(ctx, customer); err != nil {
		return nil, "", err
	}

	token, err := s.generateJWT(customer)
	if err != nil {
		return nil, "", err
	}
	return customer, token, nil
}

func (s *CustomerService) Login(ctx context.Context, req model.LoginRequest) (*model.Customer, string, error) {
	customer, err := s.repo.GetCustomerByEmail(ctx, req.Email)
	if err != nil {
		return nil, "", err
	}
	if customer == nil {
		return nil, "", fmt.Errorf("invalid email or password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(customer.PasswordHash), []byte(req.Password)); err != nil {
		return nil, "", fmt.Errorf("invalid email or password")
	}
	token, err := s.generateJWT(customer)
	if err != nil {
		return nil, "", err
	}
	return customer, token, nil
}

func (s *CustomerService) generateJWT(c *model.Customer) (string, error) {
	claims := middleware.Claims{
		UserID: c.ID,
		Email:  c.Email,
		Name:   c.FullName,
		Role:   "CUSTOMER",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(s.cfg.JWTSecret))
}

func (s *CustomerService) ListCustomers(ctx context.Context) ([]model.Customer, error) {
	return s.repo.ListCustomers(ctx)
}

func (s *CustomerService) GetLands(ctx context.Context) ([]model.Land, string, error) {
	var cached []model.Land
	if hit, err := s.keydb.GetJSON(ctx, "lands:all", &cached); err == nil && hit {
		return cached, "keydb", nil
	}

	if s.gw.Enabled() {
		raw, err := s.gw.Evaluate(ctx, "StateContract:GetAllLands")
		if err == nil && len(raw) > 0 {
			var lands []model.Land
			if err := json.Unmarshal(raw, &lands); err == nil {
				for i := range lands {
					_ = s.repo.UpsertLand(ctx, &lands[i])
				}
				_ = s.keydb.SetJSON(ctx, "lands:all", lands, 2*time.Minute)
				return lands, "fabric", nil
			}
		}
	}

	lands, err := s.repo.GetLands(ctx)
	if err != nil {
		return nil, "", err
	}
	if lands == nil {
		lands = []model.Land{}
	}
	_ = s.keydb.SetJSON(ctx, "lands:all", lands, 2*time.Minute)
	return lands, "mariadb", nil
}

func (s *CustomerService) GetMyTokens(ctx context.Context, customerID string) ([]model.LandToken, string, error) {
	cacheKey := "tokens:owner:" + customerID
	var cached []model.LandToken
	if hit, err := s.keydb.GetJSON(ctx, cacheKey, &cached); err == nil && hit {
		return cached, "keydb", nil
	}

	if s.gw.Enabled() {
		raw, err := s.gw.Evaluate(ctx, "StateContract:GetTokensByOwner", customerID)
		if err == nil && len(raw) > 0 {
			var tokens []model.LandToken
			if err := json.Unmarshal(raw, &tokens); err == nil {
				for i := range tokens {
					_ = s.repo.UpsertToken(ctx, &tokens[i])
				}
				_ = s.keydb.SetJSON(ctx, cacheKey, tokens, 2*time.Minute)
				return tokens, "fabric", nil
			}
		}
	}

	tokens, err := s.repo.GetTokensByOwner(ctx, customerID)
	if err != nil {
		return nil, "", err
	}
	if tokens == nil {
		tokens = []model.LandToken{}
	}
	_ = s.keydb.SetJSON(ctx, cacheKey, tokens, 2*time.Minute)
	return tokens, "mariadb", nil
}

// InitiateTransfer records the customer buy/sell request in Customer MariaDB and forwards it
// to State Government Go Backend (Customer Portal -> Customer Go Backend -> Customer MariaDB -> State Gov Go Backend).
func (s *CustomerService) InitiateTransfer(ctx context.Context, customerID, customerName string, input model.InitiateTransferInput) (*model.TransferRequest, error) {
	if input.RequestType != "BUY" && input.RequestType != "SELL" {
		return nil, fmt.Errorf("requestType must be BUY or SELL")
	}

	// Resolve land price & seller/buyer IDs
	land, err := s.repo.GetLandByID(ctx, input.LandID)
	if err != nil {
		return nil, err
	}
	if land == nil && s.gw.Enabled() {
		raw, err := s.gw.Evaluate(ctx, "StateContract:GetLand", input.LandID)
		if err == nil && len(raw) > 0 {
			var l model.Land
			if json.Unmarshal(raw, &l) == nil {
				land = &l
				_ = s.repo.UpsertLand(ctx, land)
			}
		}
	}
	if land == nil {
		return nil, fmt.Errorf("land %s not found", input.LandID)
	}

	fromOwnerID := input.FromOwnerID
	toOwnerID := input.ToOwnerID
	toOwnerName := input.ToOwnerName

	if input.RequestType == "BUY" {
		if fromOwnerID == "" {
			fromOwnerID = land.OwnerID
		}
		toOwnerID = customerID
		toOwnerName = customerName
	} else {
		fromOwnerID = customerID
		if toOwnerID == "" {
			return nil, fmt.Errorf("toOwnerId is required for SELL requests")
		}
		if buyer, err := s.repo.GetCustomerByID(ctx, toOwnerID); err == nil && buyer != nil {
			toOwnerName = buyer.FullName
		}
	}

	if fromOwnerID == toOwnerID {
		return nil, fmt.Errorf("cannot transfer land tokens to yourself")
	}

	transfer := &model.TransferRequest{
		TransferID:  "TRF-" + uuid.NewString()[:8],
		LandID:      input.LandID,
		FromOwnerID: fromOwnerID,
		ToOwnerID:   toOwnerID,
		ToOwnerName: toOwnerName,
		TokenAmount: input.TokenAmount,
		TotalPrice:  float64(input.TokenAmount) * land.PricePerToken,
		RequestType: input.RequestType,
		Status:      "INITIATED",
	}

	// 1. Persist in Customer MariaDB
	if err := s.repo.UpsertTransfer(ctx, transfer); err != nil {
		return nil, err
	}

	// 2. Forward to State Government Go Backend
	payloadBytes, _ := json.Marshal(transfer)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.StateServiceURL+"/api/v1/internal/transfers/initiate", bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-API-Key", s.cfg.InternalAPIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to forward request to state-service: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("state-service rejected transfer: %s", string(body))
	}

	var stateResp struct {
		Success bool                  `json:"success"`
		Data    model.TransferRequest `json:"data"`
		Error   string                `json:"error"`
	}
	if err := json.Unmarshal(body, &stateResp); err == nil && stateResp.Success {
		transfer = &stateResp.Data
		_ = s.repo.UpsertTransfer(ctx, transfer)
	}

	_ = s.keydb.Delete(ctx, "lands:all", "land:"+input.LandID, "tokens:owner:"+fromOwnerID, "tokens:owner:"+toOwnerID)
	return transfer, nil
}

func (s *CustomerService) ListLandForSale(ctx context.Context, customerID, landID string, input model.ListLandInput) error {
	payload, _ := json.Marshal(map[string]interface{}{
		"landId":        landID,
		"ownerId":       customerID,
		"tokenAmount":   input.TokenAmount,
		"pricePerToken": input.PricePerToken,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.StateServiceURL+"/api/v1/internal/lands/list", bytes.NewReader(payload))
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
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("state-service failed to list land: %s", string(b))
	}
	_ = s.keydb.Delete(ctx, "lands:all", "land:"+landID)
	return nil
}

func (s *CustomerService) GetMyTransfers(ctx context.Context, customerID string) ([]model.TransferRequest, error) {
	list, err := s.repo.GetTransfersByCustomer(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []model.TransferRequest{}
	}
	return list, nil
}

// SyncFromInternalEvent allows state/operator services to notify customer-service on state updates in addition to Fabric Event Listener.
func (s *CustomerService) SyncFromInternalEvent(ctx context.Context, eventType string, rawPayload json.RawMessage) error {
	switch eventType {
	case "LandCreated", "LandUpdated":
		var land model.Land
		if err := json.Unmarshal(rawPayload, &land); err != nil {
			return err
		}
		if err := s.repo.UpsertLand(ctx, &land); err != nil {
			return err
		}
		_ = s.keydb.Delete(ctx, "lands:all", "land:"+land.LandID)
	case "TokenUpdated":
		var tok model.LandToken
		if err := json.Unmarshal(rawPayload, &tok); err != nil {
			return err
		}
		if err := s.repo.UpsertToken(ctx, &tok); err != nil {
			return err
		}
		_ = s.keydb.Delete(ctx, "tokens:owner:"+tok.OwnerID)
	case "TransferUpdated":
		var tr model.TransferRequest
		if err := json.Unmarshal(rawPayload, &tr); err != nil {
			return err
		}
		if err := s.repo.UpsertTransfer(ctx, &tr); err != nil {
			return err
		}
		_ = s.keydb.Delete(ctx, "tokens:owner:"+tr.FromOwnerID, "tokens:owner:"+tr.ToOwnerID)
	}
	return nil
}
