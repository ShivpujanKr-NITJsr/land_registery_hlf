package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/land-registry/customer-service/internal/model"
)

type CustomerRepository struct {
	db *sql.DB
}

func NewCustomerRepository(db *sql.DB) *CustomerRepository {
	_, _ = db.Exec(`ALTER TABLE lands_cache ADD COLUMN IF NOT EXISTS details_json LONGTEXT`)
	_, _ = db.Exec(`ALTER TABLE customer_transfers ADD COLUMN IF NOT EXISTS payment_id VARCHAR(64) DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE customer_transfers ADD COLUMN IF NOT EXISTS payment_status VARCHAR(32) DEFAULT 'NONE'`)
	_, _ = db.Exec(`ALTER TABLE customer_transfers ADD COLUMN IF NOT EXISTS to_relation VARCHAR(32) DEFAULT 'BUYER'`)
	_, _ = db.Exec(`ALTER TABLE customer_transfers ADD COLUMN IF NOT EXISTS to_parent_owner_id VARCHAR(64) DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE customer_transfers ADD COLUMN IF NOT EXISTS deed_number VARCHAR(64) DEFAULT ''`)
	return &CustomerRepository{db: db}
}

func (r *CustomerRepository) CreateCustomer(ctx context.Context, c *model.Customer) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO customers (id, full_name, email, password_hash, phone, kyc_status) VALUES (?, ?, ?, ?, ?, ?)`,
		c.ID, c.FullName, c.Email, c.PasswordHash, c.Phone, c.KYCStatus,
	)
	return err
}

func (r *CustomerRepository) GetCustomerByEmail(ctx context.Context, email string) (*model.Customer, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, full_name, email, password_hash, phone, kyc_status, created_at FROM customers WHERE email = ?`,
		email,
	)
	var c model.Customer
	if err := row.Scan(&c.ID, &c.FullName, &c.Email, &c.PasswordHash, &c.Phone, &c.KYCStatus, &c.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *CustomerRepository) GetCustomerByID(ctx context.Context, id string) (*model.Customer, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, full_name, email, password_hash, phone, kyc_status, created_at FROM customers WHERE id = ?`,
		id,
	)
	var c model.Customer
	if err := row.Scan(&c.ID, &c.FullName, &c.Email, &c.PasswordHash, &c.Phone, &c.KYCStatus, &c.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *CustomerRepository) ListCustomers(ctx context.Context) ([]model.Customer, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, full_name, email, phone, kyc_status, created_at FROM customers ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Customer
	for rows.Next() {
		var c model.Customer
		if err := rows.Scan(&c.ID, &c.FullName, &c.Email, &c.Phone, &c.KYCStatus, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *CustomerRepository) UpsertLand(ctx context.Context, l *model.Land) error {
	detailsBytes, _ := json.Marshal(l)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO lands_cache (
			land_id, parcel_number, survey_number, title, location, district, state_name,
			area_sq_ft, valuation, price_per_token, total_tokens, available_tokens, token_symbol,
			owner_id, owner_name, status, details_json, verified_by_state, verified_by_operator
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			parcel_number=VALUES(parcel_number), survey_number=VALUES(survey_number),
			title=VALUES(title), location=VALUES(location), district=VALUES(district),
			state_name=VALUES(state_name), area_sq_ft=VALUES(area_sq_ft), valuation=VALUES(valuation),
			price_per_token=VALUES(price_per_token), total_tokens=VALUES(total_tokens),
			available_tokens=VALUES(available_tokens), token_symbol=VALUES(token_symbol),
			owner_id=VALUES(owner_id), owner_name=VALUES(owner_name), status=VALUES(status),
			details_json=VALUES(details_json),
			verified_by_state=VALUES(verified_by_state), verified_by_operator=VALUES(verified_by_operator)
	`, l.LandID, l.ParcelNumber, l.SurveyNumber, l.Title, l.Location, l.District, l.State,
		l.AreaSqFt, l.Valuation, l.PricePerToken, l.TotalTokens, l.AvailableTokens, l.TokenSymbol,
		l.OwnerID, l.OwnerName, l.Status, string(detailsBytes), l.VerifiedByState, l.VerifiedByOperator)
	return err
}

func (r *CustomerRepository) GetLands(ctx context.Context) ([]model.Land, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT land_id, parcel_number, survey_number, title, location, district, state_name,
			area_sq_ft, valuation, price_per_token, total_tokens, available_tokens, token_symbol,
			owner_id, owner_name, status, COALESCE(details_json, ''), verified_by_state, verified_by_operator
		FROM lands_cache ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lands []model.Land
	for rows.Next() {
		var l model.Land
		var detailsJSON string
		if err := rows.Scan(
			&l.LandID, &l.ParcelNumber, &l.SurveyNumber, &l.Title, &l.Location, &l.District, &l.State,
			&l.AreaSqFt, &l.Valuation, &l.PricePerToken, &l.TotalTokens, &l.AvailableTokens, &l.TokenSymbol,
			&l.OwnerID, &l.OwnerName, &l.Status, &detailsJSON, &l.VerifiedByState, &l.VerifiedByOperator,
		); err != nil {
			return nil, err
		}
		if detailsJSON != "" {
			var full model.Land
			if json.Unmarshal([]byte(detailsJSON), &full) == nil && full.LandID != "" {
				l = full
			}
		}
		if l.CurrentOwners == nil {
			l.CurrentOwners = []model.CurrentOwnerShare{}
		}
		if l.PreviousOwners == nil {
			l.PreviousOwners = []model.OwnershipHistoryRecord{}
		}
		lands = append(lands, l)
	}
	return lands, rows.Err()
}

func (r *CustomerRepository) GetLandByID(ctx context.Context, landID string) (*model.Land, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT land_id, parcel_number, survey_number, title, location, district, state_name,
			area_sq_ft, valuation, price_per_token, total_tokens, available_tokens, token_symbol,
			owner_id, owner_name, status, COALESCE(details_json, ''), verified_by_state, verified_by_operator
		FROM lands_cache WHERE land_id = ?
	`, landID)
	var l model.Land
	var detailsJSON string
	if err := row.Scan(
		&l.LandID, &l.ParcelNumber, &l.SurveyNumber, &l.Title, &l.Location, &l.District, &l.State,
		&l.AreaSqFt, &l.Valuation, &l.PricePerToken, &l.TotalTokens, &l.AvailableTokens, &l.TokenSymbol,
		&l.OwnerID, &l.OwnerName, &l.Status, &detailsJSON, &l.VerifiedByState, &l.VerifiedByOperator,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if detailsJSON != "" {
		var full model.Land
		if json.Unmarshal([]byte(detailsJSON), &full) == nil && full.LandID != "" {
			l = full
		}
	}
	return &l, nil
}

func (r *CustomerRepository) UpsertToken(ctx context.Context, t *model.LandToken) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO customer_tokens (token_id, land_id, token_symbol, owner_id, owner_name, balance, locked_balance, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			owner_name=VALUES(owner_name), balance=VALUES(balance), locked_balance=VALUES(locked_balance), status=VALUES(status)
	`, t.TokenID, t.LandID, t.TokenSymbol, t.OwnerID, t.OwnerName, t.Balance, t.LockedBalance, t.Status)
	return err
}

func (r *CustomerRepository) GetTokensByOwner(ctx context.Context, ownerID string) ([]model.LandToken, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT token_id, land_id, token_symbol, owner_id, owner_name, balance, locked_balance, status
		FROM customer_tokens WHERE owner_id = ? ORDER BY updated_at DESC
	`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []model.LandToken
	for rows.Next() {
		var t model.LandToken
		if err := rows.Scan(&t.TokenID, &t.LandID, &t.TokenSymbol, &t.OwnerID, &t.OwnerName, &t.Balance, &t.LockedBalance, &t.Status); err != nil {
			return nil, err
		}
		tokens = append(tokens, t)
	}
	return tokens, rows.Err()
}

func (r *CustomerRepository) UpsertTransfer(ctx context.Context, tr *model.TransferRequest) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO customer_transfers (
			transfer_id, land_id, from_owner_id, to_owner_id, to_owner_name,
			token_amount, total_price, request_type, status, payment_id, payment_status,
			state_approved_by, operator_approved_by, rejection_reason, tx_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			status=VALUES(status), payment_id=VALUES(payment_id), payment_status=VALUES(payment_status),
			state_approved_by=VALUES(state_approved_by), operator_approved_by=VALUES(operator_approved_by),
			rejection_reason=VALUES(rejection_reason), tx_id=VALUES(tx_id)
	`, tr.TransferID, tr.LandID, tr.FromOwnerID, tr.ToOwnerID, tr.ToOwnerName,
		tr.TokenAmount, tr.TotalPrice, tr.RequestType, tr.Status, tr.PaymentID, tr.PaymentStatus,
		tr.StateApprovedBy, tr.OperatorApprovedBy, tr.RejectionReason, tr.TxID)
	return err
}

func (r *CustomerRepository) GetTransfersByCustomer(ctx context.Context, customerID string) ([]model.TransferRequest, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT transfer_id, land_id, from_owner_id, to_owner_id, to_owner_name,
			token_amount, total_price, request_type, status, COALESCE(payment_id, ''),
			COALESCE(payment_status, 'NONE'), state_approved_by,
			operator_approved_by, COALESCE(rejection_reason, ''), tx_id
		FROM customer_transfers
		WHERE from_owner_id = ? OR to_owner_id = ?
		ORDER BY updated_at DESC
	`, customerID, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.TransferRequest
	for rows.Next() {
		var tr model.TransferRequest
		if err := rows.Scan(
			&tr.TransferID, &tr.LandID, &tr.FromOwnerID, &tr.ToOwnerID, &tr.ToOwnerName,
			&tr.TokenAmount, &tr.TotalPrice, &tr.RequestType, &tr.Status, &tr.PaymentID,
			&tr.PaymentStatus, &tr.StateApprovedBy, &tr.OperatorApprovedBy, &tr.RejectionReason, &tr.TxID,
		); err != nil {
			return nil, err
		}
		list = append(list, tr)
	}
	return list, rows.Err()
}
