package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/land-registry/state-service/internal/model"
)

type StateRepository struct {
	db *sql.DB
}

func NewStateRepository(db *sql.DB) *StateRepository {
	_, _ = db.Exec(`ALTER TABLE registered_lands ADD COLUMN IF NOT EXISTS details_json LONGTEXT`)
	_, _ = db.Exec(`ALTER TABLE state_transfer_reviews ADD COLUMN IF NOT EXISTS payment_id VARCHAR(64) DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE state_transfer_reviews ADD COLUMN IF NOT EXISTS payment_status VARCHAR(32) DEFAULT 'NONE'`)
	_, _ = db.Exec(`ALTER TABLE state_transfer_reviews ADD COLUMN IF NOT EXISTS to_relation VARCHAR(32) DEFAULT 'BUYER'`)
	_, _ = db.Exec(`ALTER TABLE state_transfer_reviews ADD COLUMN IF NOT EXISTS to_parent_owner_id VARCHAR(64) DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE state_transfer_reviews ADD COLUMN IF NOT EXISTS deed_number VARCHAR(64) DEFAULT ''`)
	return &StateRepository{db: db}
}

func (r *StateRepository) EnsureSeedAdmin(ctx context.Context, id, username, email, passwordHash, badgeID string) error {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM state_admins WHERE email = ?`, email).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO state_admins (id, username, email, password_hash, badge_id) VALUES (?, ?, ?, ?, ?)`,
		id, username, email, passwordHash, badgeID,
	)
	return err
}

func (r *StateRepository) GetAdminByEmail(ctx context.Context, email string) (*model.StateAdmin, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, username, email, password_hash, department, badge_id, created_at FROM state_admins WHERE email = ?`,
		email,
	)
	var a model.StateAdmin
	if err := row.Scan(&a.ID, &a.Username, &a.Email, &a.PasswordHash, &a.Department, &a.BadgeID, &a.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *StateRepository) UpsertLand(ctx context.Context, l *model.Land) error {
	detailsBytes, _ := json.Marshal(l)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO registered_lands (
			land_id, parcel_number, survey_number, title, location, district, state_name,
			area_sq_ft, valuation, price_per_token, total_tokens, available_tokens, token_symbol,
			owner_id, owner_name, status, details_json, tx_id, created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			price_per_token=VALUES(price_per_token), available_tokens=VALUES(available_tokens),
			owner_id=VALUES(owner_id), owner_name=VALUES(owner_name), status=VALUES(status),
			details_json=VALUES(details_json), tx_id=VALUES(tx_id)
	`, l.LandID, l.ParcelNumber, l.SurveyNumber, l.Title, l.Location, l.District, l.State,
		l.AreaSqFt, l.Valuation, l.PricePerToken, l.TotalTokens, l.AvailableTokens, l.TokenSymbol,
		l.OwnerID, l.OwnerName, l.Status, string(detailsBytes), l.TxID, l.CreatedBy)
	return err
}

func (r *StateRepository) ListLands(ctx context.Context) ([]model.Land, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT land_id, parcel_number, survey_number, title, location, district, state_name,
			area_sq_ft, valuation, price_per_token, total_tokens, available_tokens, token_symbol,
			owner_id, owner_name, status, COALESCE(details_json, ''), COALESCE(tx_id, ''), created_by
		FROM registered_lands ORDER BY updated_at DESC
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
			&l.OwnerID, &l.OwnerName, &l.Status, &detailsJSON, &l.TxID, &l.CreatedBy,
		); err != nil {
			return nil, err
		}
		if detailsJSON != "" {
			var full model.Land
			if json.Unmarshal([]byte(detailsJSON), &full) == nil && full.LandID != "" {
				full.TxID = l.TxID
				if full.CreatedBy == "" {
					full.CreatedBy = l.CreatedBy
				}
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

func (r *StateRepository) UpsertTransferReview(ctx context.Context, tr *model.TransferReview) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO state_transfer_reviews (
			transfer_id, land_id, from_owner_id, to_owner_id, to_owner_name,
			to_relation, to_parent_owner_id, deed_number,
			token_amount, total_price, request_type, status, payment_id, payment_status, reviewed_by, remarks, tx_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			status=VALUES(status), payment_id=VALUES(payment_id), payment_status=VALUES(payment_status),
			reviewed_by=VALUES(reviewed_by), remarks=VALUES(remarks), tx_id=VALUES(tx_id)
	`, tr.TransferID, tr.LandID, tr.FromOwnerID, tr.ToOwnerID, tr.ToOwnerName,
		tr.ToRelation, tr.ToParentOwnerID, tr.DeedNumber,
		tr.TokenAmount, tr.TotalPrice, tr.RequestType, tr.Status, tr.PaymentID, tr.PaymentStatus, tr.ReviewedBy, tr.Remarks, tr.TxID)
	return err
}

func (r *StateRepository) GetTransferByID(ctx context.Context, transferID string) (*model.TransferReview, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT transfer_id, land_id, from_owner_id, to_owner_id, to_owner_name,
			COALESCE(to_relation, 'BUYER'), COALESCE(to_parent_owner_id, ''), COALESCE(deed_number, ''),
			token_amount, total_price, request_type, status, COALESCE(payment_id, ''),
			COALESCE(payment_status, 'NONE'), COALESCE(reviewed_by, ''), COALESCE(remarks, ''), COALESCE(tx_id, '')
		FROM state_transfer_reviews WHERE transfer_id = ?
	`, transferID)
	var tr model.TransferReview
	if err := row.Scan(
		&tr.TransferID, &tr.LandID, &tr.FromOwnerID, &tr.ToOwnerID, &tr.ToOwnerName,
		&tr.ToRelation, &tr.ToParentOwnerID, &tr.DeedNumber,
		&tr.TokenAmount, &tr.TotalPrice, &tr.RequestType, &tr.Status, &tr.PaymentID,
		&tr.PaymentStatus, &tr.ReviewedBy, &tr.Remarks, &tr.TxID,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &tr, nil
}

func (r *StateRepository) ListTransfers(ctx context.Context) ([]model.TransferReview, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT transfer_id, land_id, from_owner_id, to_owner_id, to_owner_name,
			COALESCE(to_relation, 'BUYER'), COALESCE(to_parent_owner_id, ''), COALESCE(deed_number, ''),
			token_amount, total_price, request_type, status, COALESCE(payment_id, ''),
			COALESCE(payment_status, 'NONE'), COALESCE(reviewed_by, ''), COALESCE(remarks, ''), COALESCE(tx_id, '')
		FROM state_transfer_reviews ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.TransferReview
	for rows.Next() {
		var tr model.TransferReview
		if err := rows.Scan(
			&tr.TransferID, &tr.LandID, &tr.FromOwnerID, &tr.ToOwnerID, &tr.ToOwnerName,
			&tr.ToRelation, &tr.ToParentOwnerID, &tr.DeedNumber,
			&tr.TokenAmount, &tr.TotalPrice, &tr.RequestType, &tr.Status, &tr.PaymentID,
			&tr.PaymentStatus, &tr.ReviewedBy, &tr.Remarks, &tr.TxID,
		); err != nil {
			return nil, err
		}
		list = append(list, tr)
	}
	return list, rows.Err()
}
