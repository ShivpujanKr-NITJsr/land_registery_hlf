package provider

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/land-registry/payment-service/internal/model"
)

// MockPaymentProvider implements PaymentProvider with ACID MariaDB escrow & wallet settlement.
type MockPaymentProvider struct {
	db *sql.DB
}

func NewMockPaymentProvider(db *sql.DB) *MockPaymentProvider {
	return &MockPaymentProvider{db: db}
}

func (m *MockPaymentProvider) Name() string {
	return "MOCK_GATEWAY"
}

func (m *MockPaymentProvider) ensureWalletTx(ctx context.Context, tx *sql.Tx, ownerID, ownerName string) (*model.Wallet, error) {
	_, err := tx.ExecContext(ctx, `
		INSERT IGNORE INTO wallets (owner_id, owner_name, currency, available_balance, escrow_balance)
		VALUES (?, ?, 'USD', 0, 0)
	`, ownerID, ownerName)
	if err != nil {
		return nil, err
	}

	row := tx.QueryRowContext(ctx, `
		SELECT owner_id, owner_name, currency, available_balance, escrow_balance, updated_at
		FROM wallets WHERE owner_id = ? FOR UPDATE
	`, ownerID)
	var w model.Wallet
	if err := row.Scan(&w.OwnerID, &w.OwnerName, &w.Currency, &w.AvailableBalance, &w.EscrowBalance, &w.UpdatedAt); err != nil {
		return nil, err
	}
	if ownerName != "" && w.OwnerName == "" {
		w.OwnerName = ownerName
		_, _ = tx.ExecContext(ctx, `UPDATE wallets SET owner_name = ? WHERE owner_id = ?`, ownerName, ownerID)
	}
	return &w, nil
}

func (m *MockPaymentProvider) GetWallet(ctx context.Context, ownerID string) (*model.Wallet, error) {
	_, err := m.db.ExecContext(ctx, `
		INSERT IGNORE INTO wallets (owner_id, owner_name, currency, available_balance, escrow_balance)
		VALUES (?, '', 'USD', 0, 0)
	`, ownerID)
	if err != nil {
		return nil, err
	}
	row := m.db.QueryRowContext(ctx, `
		SELECT owner_id, owner_name, currency, available_balance, escrow_balance, updated_at
		FROM wallets WHERE owner_id = ?
	`, ownerID)
	var w model.Wallet
	if err := row.Scan(&w.OwnerID, &w.OwnerName, &w.Currency, &w.AvailableBalance, &w.EscrowBalance, &w.UpdatedAt); err != nil {
		return nil, err
	}
	return &w, nil
}

func (m *MockPaymentProvider) Deposit(ctx context.Context, ownerID, ownerName string, amount float64, remarks string) (*model.Wallet, *model.PaymentTransaction, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	w, err := m.ensureWalletTx(ctx, tx, ownerID, ownerName)
	if err != nil {
		return nil, nil, err
	}
	w.AvailableBalance += amount
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET available_balance = ? WHERE owner_id = ?`, w.AvailableBalance, ownerID); err != nil {
		return nil, nil, err
	}

	pt := &model.PaymentTransaction{
		PaymentID:    "PAY-" + uuid.NewString()[:8],
		ToOwnerID:    ownerID,
		Amount:       amount,
		Currency:     "USD",
		TxType:       "DEPOSIT",
		Status:       "COMPLETED",
		ProviderName: m.Name(),
		ProviderRef:  "MOCK-BANK-" + uuid.NewString()[:8],
		Remarks:      remarks,
		CreatedAt:    time.Now().UTC(),
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment_transactions (payment_id, transfer_id, from_owner_id, to_owner_id, amount, currency, tx_type, status, provider_name, provider_ref, remarks)
		VALUES (?, '', 'EXTERNAL_BANK', ?, ?, ?, ?, ?, ?, ?, ?)
	`, pt.PaymentID, pt.ToOwnerID, pt.Amount, pt.Currency, pt.TxType, pt.Status, pt.ProviderName, pt.ProviderRef, pt.Remarks); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	log.Printf("[FLOW] [PAYMENT] POST /api/v1/wallets/deposit -> Credited $%.2f to %s (%s) | New balance=$%.2f | Ref=%s", amount, ownerName, ownerID, w.AvailableBalance, pt.PaymentID)
	return w, pt, nil
}

func (m *MockPaymentProvider) Withdraw(ctx context.Context, ownerID string, amount float64, remarks string) (*model.Wallet, *model.PaymentTransaction, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	w, err := m.ensureWalletTx(ctx, tx, ownerID, "")
	if err != nil {
		return nil, nil, err
	}
	if w.AvailableBalance < amount {
		return nil, nil, fmt.Errorf("insufficient available balance ($%.2f < $%.2f)", w.AvailableBalance, amount)
	}
	w.AvailableBalance -= amount
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET available_balance = ? WHERE owner_id = ?`, w.AvailableBalance, ownerID); err != nil {
		return nil, nil, err
	}

	pt := &model.PaymentTransaction{
		PaymentID:    "PAY-" + uuid.NewString()[:8],
		FromOwnerID:  ownerID,
		ToOwnerID:    "EXTERNAL_BANK",
		Amount:       amount,
		Currency:     "USD",
		TxType:       "WITHDRAW",
		Status:       "COMPLETED",
		ProviderName: m.Name(),
		ProviderRef:  "MOCK-PAYOUT-" + uuid.NewString()[:8],
		Remarks:      remarks,
		CreatedAt:    time.Now().UTC(),
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment_transactions (payment_id, transfer_id, from_owner_id, to_owner_id, amount, currency, tx_type, status, provider_name, provider_ref, remarks)
		VALUES (?, '', ?, 'EXTERNAL_BANK', ?, ?, ?, ?, ?, ?, ?)
	`, pt.PaymentID, pt.FromOwnerID, pt.Amount, pt.Currency, pt.TxType, pt.Status, pt.ProviderName, pt.ProviderRef, pt.Remarks); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	log.Printf("[FLOW] [PAYMENT] POST /api/v1/wallets/withdraw -> Debited $%.2f from %s to bank | Remaining balance=$%.2f | Ref=%s", amount, ownerID, w.AvailableBalance, pt.PaymentID)
	return w, pt, nil
}

func (m *MockPaymentProvider) HoldEscrow(ctx context.Context, transferID, buyerID, sellerID string, amount float64, description string) (*model.PaymentTransaction, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	buyer, err := m.ensureWalletTx(ctx, tx, buyerID, "")
	if err != nil {
		return nil, err
	}
	if buyer.AvailableBalance < amount {
		return nil, fmt.Errorf("insufficient buyer funds in wallet: available $%.2f, required $%.2f", buyer.AvailableBalance, amount)
	}

	buyer.AvailableBalance -= amount
	buyer.EscrowBalance += amount
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET available_balance = ?, escrow_balance = ? WHERE owner_id = ?`,
		buyer.AvailableBalance, buyer.EscrowBalance, buyerID); err != nil {
		return nil, err
	}

	pt := &model.PaymentTransaction{
		PaymentID:    "PAY-" + uuid.NewString()[:8],
		TransferID:   transferID,
		FromOwnerID:  buyerID,
		ToOwnerID:    sellerID,
		Amount:       amount,
		Currency:     "USD",
		TxType:       "ESCROW_HOLD",
		Status:       "HELD",
		ProviderName: m.Name(),
		ProviderRef:  "MOCK-ESCROW-" + uuid.NewString()[:8],
		Remarks:      description,
		CreatedAt:    time.Now().UTC(),
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment_transactions (payment_id, transfer_id, from_owner_id, to_owner_id, amount, currency, tx_type, status, provider_name, provider_ref, remarks)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, pt.PaymentID, pt.TransferID, pt.FromOwnerID, pt.ToOwnerID, pt.Amount, pt.Currency, pt.TxType, pt.Status, pt.ProviderName, pt.ProviderRef, pt.Remarks); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [PAYMENT] POST /api/v1/payments/escrow/hold -> Held $%.2f from buyer %s for %s | Ref=%s", amount, buyerID, transferID, pt.PaymentID)
	return pt, nil
}

func (m *MockPaymentProvider) ReleaseEscrow(ctx context.Context, transferID, remarks string) (*model.PaymentTransaction, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row := tx.QueryRowContext(ctx, `
		SELECT payment_id, from_owner_id, to_owner_id, amount, status
		FROM payment_transactions WHERE transfer_id = ? AND tx_type = 'ESCROW_HOLD' FOR UPDATE
	`, transferID)

	var holdID, buyerID, sellerID, status string
	var amount float64
	if err := row.Scan(&holdID, &buyerID, &sellerID, &amount, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("escrow hold not found for transfer %s", transferID)
		}
		return nil, err
	}
	if status == "SETTLED" {
		return nil, fmt.Errorf("escrow for transfer %s is already settled", transferID)
	}
	if status != "HELD" {
		return nil, fmt.Errorf("escrow for transfer %s is not HELD (status: %s)", transferID, status)
	}

	buyer, err := m.ensureWalletTx(ctx, tx, buyerID, "")
	if err != nil {
		return nil, err
	}
	if buyer.EscrowBalance < amount {
		return nil, fmt.Errorf("buyer escrow balance mismatch: $%.2f < $%.2f", buyer.EscrowBalance, amount)
	}
	buyer.EscrowBalance -= amount
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET escrow_balance = ? WHERE owner_id = ?`, buyer.EscrowBalance, buyerID); err != nil {
		return nil, err
	}

	seller, err := m.ensureWalletTx(ctx, tx, sellerID, "")
	if err != nil {
		return nil, err
	}
	seller.AvailableBalance += amount
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET available_balance = ? WHERE owner_id = ?`, seller.AvailableBalance, sellerID); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE payment_transactions SET status = 'SETTLED' WHERE payment_id = ?`, holdID); err != nil {
		return nil, err
	}

	pt := &model.PaymentTransaction{
		PaymentID:    "PAY-" + uuid.NewString()[:8],
		TransferID:   transferID,
		FromOwnerID:  buyerID,
		ToOwnerID:    sellerID,
		Amount:       amount,
		Currency:     "USD",
		TxType:       "ESCROW_RELEASE",
		Status:       "COMPLETED",
		ProviderName: m.Name(),
		ProviderRef:  "MOCK-SETTLE-" + uuid.NewString()[:8],
		Remarks:      remarks,
		CreatedAt:    time.Now().UTC(),
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment_transactions (payment_id, transfer_id, from_owner_id, to_owner_id, amount, currency, tx_type, status, provider_name, provider_ref, remarks)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, pt.PaymentID, pt.TransferID, pt.FromOwnerID, pt.ToOwnerID, pt.Amount, pt.Currency, pt.TxType, pt.Status, pt.ProviderName, pt.ProviderRef, pt.Remarks); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [PAYMENT] POST /api/v1/payments/escrow/release -> Released $%.2f from %s escrow to seller %s for %s | Ref=%s", amount, buyerID, sellerID, transferID, pt.PaymentID)
	return pt, nil
}

func (m *MockPaymentProvider) RefundEscrow(ctx context.Context, transferID, remarks string) (*model.PaymentTransaction, error) {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row := tx.QueryRowContext(ctx, `
		SELECT payment_id, from_owner_id, to_owner_id, amount, status
		FROM payment_transactions WHERE transfer_id = ? AND tx_type = 'ESCROW_HOLD' FOR UPDATE
	`, transferID)

	var holdID, buyerID, sellerID, status string
	var amount float64
	if err := row.Scan(&holdID, &buyerID, &sellerID, &amount, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("escrow hold not found for transfer %s", transferID)
		}
		return nil, err
	}
	if status != "HELD" {
		return &model.PaymentTransaction{TransferID: transferID, Status: status}, nil
	}

	buyer, err := m.ensureWalletTx(ctx, tx, buyerID, "")
	if err != nil {
		return nil, err
	}
	if buyer.EscrowBalance >= amount {
		buyer.EscrowBalance -= amount
		buyer.AvailableBalance += amount
	}
	if _, err := tx.ExecContext(ctx, `UPDATE wallets SET available_balance = ?, escrow_balance = ? WHERE owner_id = ?`,
		buyer.AvailableBalance, buyer.EscrowBalance, buyerID); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE payment_transactions SET status = 'REFUNDED' WHERE payment_id = ?`, holdID); err != nil {
		return nil, err
	}

	pt := &model.PaymentTransaction{
		PaymentID:    "PAY-" + uuid.NewString()[:8],
		TransferID:   transferID,
		FromOwnerID:  sellerID,
		ToOwnerID:    buyerID,
		Amount:       amount,
		Currency:     "USD",
		TxType:       "ESCROW_REFUND",
		Status:       "COMPLETED",
		ProviderName: m.Name(),
		ProviderRef:  "MOCK-REFUND-" + uuid.NewString()[:8],
		Remarks:      remarks,
		CreatedAt:    time.Now().UTC(),
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payment_transactions (payment_id, transfer_id, from_owner_id, to_owner_id, amount, currency, tx_type, status, provider_name, provider_ref, remarks)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, pt.PaymentID, pt.TransferID, pt.FromOwnerID, pt.ToOwnerID, pt.Amount, pt.Currency, pt.TxType, pt.Status, pt.ProviderName, pt.ProviderRef, pt.Remarks); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	log.Printf("[FLOW] [PAYMENT] POST /api/v1/payments/escrow/refund -> Refunded $%.2f back to buyer %s for %s | Ref=%s", amount, buyerID, transferID, pt.PaymentID)
	return pt, nil
}

func (m *MockPaymentProvider) ListTransactions(ctx context.Context, ownerID string) ([]model.PaymentTransaction, error) {
	rows, err := m.db.QueryContext(ctx, `
		SELECT payment_id, COALESCE(transfer_id, ''), from_owner_id, to_owner_id, amount, currency,
			tx_type, status, provider_name, COALESCE(provider_ref, ''), COALESCE(remarks, ''), created_at
		FROM payment_transactions
		WHERE from_owner_id = ? OR to_owner_id = ?
		ORDER BY created_at DESC LIMIT 100
	`, ownerID, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.PaymentTransaction
	for rows.Next() {
		var pt model.PaymentTransaction
		if err := rows.Scan(
			&pt.PaymentID, &pt.TransferID, &pt.FromOwnerID, &pt.ToOwnerID, &pt.Amount, &pt.Currency,
			&pt.TxType, &pt.Status, &pt.ProviderName, &pt.ProviderRef, &pt.Remarks, &pt.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, pt)
	}
	if list == nil {
		list = []model.PaymentTransaction{}
	}
	return list, rows.Err()
}
