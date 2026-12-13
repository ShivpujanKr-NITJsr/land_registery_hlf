package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/land-registry/operator-service/internal/model"
)

type OperatorRepository struct {
	db *sql.DB
}

func NewOperatorRepository(db *sql.DB) *OperatorRepository {
	_, _ = db.Exec(`ALTER TABLE operator_transfer_queue ADD COLUMN IF NOT EXISTS payment_id VARCHAR(64) DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE operator_transfer_queue ADD COLUMN IF NOT EXISTS payment_status VARCHAR(32) DEFAULT 'NONE'`)
	return &OperatorRepository{db: db}
}

func (r *OperatorRepository) EnsureSeedAdmin(ctx context.Context, id, username, email, passwordHash, licenseNo string) error {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM operator_admins WHERE email = ?`, email).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO operator_admins (id, username, email, password_hash, license_no) VALUES (?, ?, ?, ?, ?)`,
		id, username, email, passwordHash, licenseNo,
	)
	return err
}

func (r *OperatorRepository) GetAdminByEmail(ctx context.Context, email string) (*model.OperatorAdmin, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, username, email, password_hash, license_no, created_at FROM operator_admins WHERE email = ?`,
		email,
	)
	var a model.OperatorAdmin
	if err := row.Scan(&a.ID, &a.Username, &a.Email, &a.PasswordHash, &a.LicenseNo, &a.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *OperatorRepository) UpsertTransfer(ctx context.Context, tr *model.OperatorTransferItem) error {
	stateApproved := tr.StateApprovedBy
	if stateApproved == "" {
		stateApproved = tr.ReviewedBy
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO operator_transfer_queue (
			transfer_id, land_id, from_owner_id, to_owner_id, to_owner_name,
			token_amount, total_price, request_type, status, payment_id, payment_status, state_approved_by,
			operator_approved_by, remarks, tx_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			status=VALUES(status), payment_id=VALUES(payment_id), payment_status=VALUES(payment_status),
			operator_approved_by=VALUES(operator_approved_by), remarks=VALUES(remarks), tx_id=VALUES(tx_id)
	`, tr.TransferID, tr.LandID, tr.FromOwnerID, tr.ToOwnerID, tr.ToOwnerName,
		tr.TokenAmount, tr.TotalPrice, tr.RequestType, tr.Status, tr.PaymentID, tr.PaymentStatus, stateApproved,
		tr.OperatorApprovedBy, tr.Remarks, tr.TxID)
	return err
}

func (r *OperatorRepository) GetTransferByID(ctx context.Context, transferID string) (*model.OperatorTransferItem, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT transfer_id, land_id, from_owner_id, to_owner_id, to_owner_name,
			token_amount, total_price, request_type, status, COALESCE(payment_id, ''),
			COALESCE(payment_status, 'NONE'), COALESCE(state_approved_by, ''),
			COALESCE(operator_approved_by, ''), COALESCE(remarks, ''), COALESCE(tx_id, '')
		FROM operator_transfer_queue WHERE transfer_id = ?
	`, transferID)
	var tr model.OperatorTransferItem
	if err := row.Scan(
		&tr.TransferID, &tr.LandID, &tr.FromOwnerID, &tr.ToOwnerID, &tr.ToOwnerName,
		&tr.TokenAmount, &tr.TotalPrice, &tr.RequestType, &tr.Status, &tr.PaymentID,
		&tr.PaymentStatus, &tr.StateApprovedBy, &tr.OperatorApprovedBy, &tr.Remarks, &tr.TxID,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &tr, nil
}

func (r *OperatorRepository) ListTransfers(ctx context.Context) ([]model.OperatorTransferItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT transfer_id, land_id, from_owner_id, to_owner_id, to_owner_name,
			token_amount, total_price, request_type, status, COALESCE(payment_id, ''),
			COALESCE(payment_status, 'NONE'), COALESCE(state_approved_by, ''),
			COALESCE(operator_approved_by, ''), COALESCE(remarks, ''), COALESCE(tx_id, '')
		FROM operator_transfer_queue ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.OperatorTransferItem
	for rows.Next() {
		var tr model.OperatorTransferItem
		if err := rows.Scan(
			&tr.TransferID, &tr.LandID, &tr.FromOwnerID, &tr.ToOwnerID, &tr.ToOwnerName,
			&tr.TokenAmount, &tr.TotalPrice, &tr.RequestType, &tr.Status, &tr.PaymentID,
			&tr.PaymentStatus, &tr.StateApprovedBy, &tr.OperatorApprovedBy, &tr.Remarks, &tr.TxID,
		); err != nil {
			return nil, err
		}
		list = append(list, tr)
	}
	return list, rows.Err()
}

func (r *OperatorRepository) InsertVerification(ctx context.Context, v *model.LandVerification) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO operator_land_verifications (verification_id, land_id, verified_by, status, remarks, tx_id)
		VALUES (?, ?, ?, ?, ?, ?)
	`, v.VerificationID, v.LandID, v.VerifiedBy, v.Status, v.Remarks, v.TxID)
	return err
}

func (r *OperatorRepository) InsertLedgerEvent(ctx context.Context, eventName, txID string, blockNumber uint64, payloadJSON string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ledger_events (event_name, tx_id, block_number, payload_json)
		VALUES (?, ?, ?, ?)
	`, eventName, txID, blockNumber, payloadJSON)
	return err
}

func (r *OperatorRepository) ListLedgerEvents(ctx context.Context) ([]model.LedgerEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, event_name, tx_id, block_number, payload_json, processed_at
		FROM ledger_events ORDER BY id DESC LIMIT 50
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []model.LedgerEvent
	for rows.Next() {
		var ev model.LedgerEvent
		if err := rows.Scan(&ev.ID, &ev.EventName, &ev.TxID, &ev.BlockNumber, &ev.PayloadJSON, &ev.ProcessedAt); err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	return events, rows.Err()
}
