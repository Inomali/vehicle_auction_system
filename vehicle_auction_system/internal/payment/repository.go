package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, payment *Payment) error
	GetByID(ctx context.Context, id string) (*Payment, error)
	GetByAuctionAndUser(ctx context.Context, auctionID, userID string) (*Payment, error)
	UpdateStatus(ctx context.Context, id, status string) error
	SetPaid(ctx context.Context, id, providerPaymentID string) error
	List(ctx context.Context, userID string, req *PaymentListRequest) ([]Payment, int64, error)
	CreateTransaction(ctx context.Context, tx *PaymentTransaction) error
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, payment *Payment) error {
	payment.ID = uuid.New().String()
	payment.CreatedAt = time.Now()
	payment.Status = PaymentStatusPending

	query := `
		INSERT INTO payments (id, auction_id, user_id, amount, provider, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		payment.ID, payment.AuctionID, payment.UserID, payment.Amount,
		payment.Provider, payment.Status, payment.CreatedAt,
	)
	return err
}

func (r *repository) GetByID(ctx context.Context, id string) (*Payment, error) {
	query := `
		SELECT id, auction_id, user_id, amount, provider, provider_payment_id, status, paid_at, created_at
		FROM payments WHERE id = $1
	`

	var p Payment
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.AuctionID, &p.UserID, &p.Amount, &p.Provider,
		&p.ProviderPaymentID, &p.Status, &p.PaidAt, &p.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *repository) GetByAuctionAndUser(ctx context.Context, auctionID, userID string) (*Payment, error) {
	query := `
		SELECT id, auction_id, user_id, amount, provider, provider_payment_id, status, paid_at, created_at
		FROM payments WHERE auction_id = $1 AND user_id = $2
	`

	var p Payment
	err := r.db.QueryRow(ctx, query, auctionID, userID).Scan(
		&p.ID, &p.AuctionID, &p.UserID, &p.Amount, &p.Provider,
		&p.ProviderPaymentID, &p.Status, &p.PaidAt, &p.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *repository) UpdateStatus(ctx context.Context, id, status string) error {
	query := `UPDATE payments SET status = $1 WHERE id = $2`
	_, err := r.db.Exec(ctx, query, status, id)
	return err
}

func (r *repository) SetPaid(ctx context.Context, id, providerPaymentID string) error {
	now := time.Now()
	query := `UPDATE payments SET status = $1, provider_payment_id = $2, paid_at = $3 WHERE id = $4`
	_, err := r.db.Exec(ctx, query, PaymentStatusSuccess, providerPaymentID, now, id)
	return err
}

func (r *repository) List(ctx context.Context, userID string, req *PaymentListRequest) ([]Payment, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage < 1 {
		req.PerPage = 20
	}

	baseQuery := `FROM payments WHERE user_id = $1`
	args := []interface{}{userID}
	argIdx := 2

	if req.Status != "" {
		baseQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, req.Status)
		argIdx++
	}

	var total int64
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PerPage
	listQuery := fmt.Sprintf(
		"SELECT id, auction_id, user_id, amount, provider, provider_payment_id, status, paid_at, created_at %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
		baseQuery, argIdx, argIdx+1,
	)
	args = append(args, req.PerPage, offset)

	rows, err := r.db.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var payments []Payment
	for rows.Next() {
		var p Payment
		if err := rows.Scan(
			&p.ID, &p.AuctionID, &p.UserID, &p.Amount, &p.Provider,
			&p.ProviderPaymentID, &p.Status, &p.PaidAt, &p.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		payments = append(payments, p)
	}

	return payments, total, nil
}

func (r *repository) CreateTransaction(ctx context.Context, tx *PaymentTransaction) error {
	tx.ID = uuid.New().String()
	tx.CreatedAt = time.Now()

	query := `
		INSERT INTO payment_transactions (id, payment_id, request_data, response_data, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(ctx, query, tx.ID, tx.PaymentID, tx.RequestData, tx.ResponseData, tx.CreatedAt)
	return err
}
