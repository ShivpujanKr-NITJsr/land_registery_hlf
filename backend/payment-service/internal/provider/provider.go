package provider

import (
	"context"

	"github.com/land-registry/payment-service/internal/model"
)

// PaymentProvider abstracts payment settlement (Mock Gateway now; Stripe/Razorpay/UPI in future).
type PaymentProvider interface {
	Name() string
	GetWallet(ctx context.Context, ownerID string) (*model.Wallet, error)
	Deposit(ctx context.Context, ownerID, ownerName string, amount float64, remarks string) (*model.Wallet, *model.PaymentTransaction, error)
	Withdraw(ctx context.Context, ownerID string, amount float64, remarks string) (*model.Wallet, *model.PaymentTransaction, error)
	HoldEscrow(ctx context.Context, transferID, buyerID, sellerID string, amount float64, description string) (*model.PaymentTransaction, error)
	ReleaseEscrow(ctx context.Context, transferID, remarks string) (*model.PaymentTransaction, error)
	RefundEscrow(ctx context.Context, transferID, remarks string) (*model.PaymentTransaction, error)
	ListTransactions(ctx context.Context, ownerID string) ([]model.PaymentTransaction, error)
}
