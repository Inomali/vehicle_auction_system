package bid

import (
	"context"
	"errors"
	"fmt"
	"time"

	"vehicle_auction_system/internal/auction"
	appErrors "vehicle_auction_system/internal/shared/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, bid *Bid) error
	PlaceBidAtomic(ctx context.Context, auctionID string, userID string, amount float64) (*Bid, float64, error)
	GetByAuctionID(ctx context.Context, auctionID string, page, perPage int) ([]Bid, int64, error)
	GetByUserID(ctx context.Context, userID string, page, perPage int) ([]Bid, int64, error)
	GetLastBid(ctx context.Context, auctionID string) (*Bid, error)
	GetLastBidTime(ctx context.Context, auctionID string) (*time.Time, error)
	CreateDeposit(ctx context.Context, deposit *BidDeposit) error
	GetDeposit(ctx context.Context, userID, auctionID string) (*BidDeposit, error)
	UpdateDepositStatus(ctx context.Context, id, status string) error
	GetUserBidsForAuction(ctx context.Context, userID, auctionID string) ([]Bid, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, bid *Bid) error {
	bid.ID = uuid.New().String()
	bid.CreatedAt = time.Now()

	query := `INSERT INTO bids (id, auction_id, user_id, amount, created_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Exec(ctx, query, bid.ID, bid.AuctionID, bid.UserID, bid.Amount, bid.CreatedAt)
	return err
}

func (r *repository) GetByAuctionID(ctx context.Context, auctionID string, page, perPage int) ([]Bid, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	var total int64
	countQuery := `SELECT COUNT(*) FROM bids WHERE auction_id = $1`
	err := r.db.QueryRow(ctx, countQuery, auctionID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	query := fmt.Sprintf(`SELECT id, auction_id, user_id, amount, created_at FROM bids WHERE auction_id = $1 ORDER BY amount DESC LIMIT $2 OFFSET $3`)

	rows, err := r.db.Query(ctx, query, auctionID, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bids []Bid
	for rows.Next() {
		var b Bid
		if err := rows.Scan(&b.ID, &b.AuctionID, &b.UserID, &b.Amount, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		bids = append(bids, b)
	}

	return bids, total, nil
}

func (r *repository) GetByUserID(ctx context.Context, userID string, page, perPage int) ([]Bid, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	var total int64
	countQuery := `SELECT COUNT(*) FROM bids WHERE user_id = $1`
	err := r.db.QueryRow(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	query := `SELECT id, auction_id, user_id, amount, created_at FROM bids WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, query, userID, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bids []Bid
	for rows.Next() {
		var b Bid
		if err := rows.Scan(&b.ID, &b.AuctionID, &b.UserID, &b.Amount, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		bids = append(bids, b)
	}

	return bids, total, nil
}

func (r *repository) GetLastBid(ctx context.Context, auctionID string) (*Bid, error) {
	query := `SELECT id, auction_id, user_id, amount, created_at FROM bids WHERE auction_id = $1 ORDER BY amount DESC LIMIT 1`

	var b Bid
	err := r.db.QueryRow(ctx, query, auctionID).Scan(&b.ID, &b.AuctionID, &b.UserID, &b.Amount, &b.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &b, nil
}

func (r *repository) GetLastBidTime(ctx context.Context, auctionID string) (*time.Time, error) {
	query := `SELECT created_at FROM bids WHERE auction_id = $1 ORDER BY created_at DESC LIMIT 1`

	var t time.Time
	err := r.db.QueryRow(ctx, query, auctionID).Scan(&t)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *repository) CreateDeposit(ctx context.Context, deposit *BidDeposit) error {
	deposit.ID = uuid.New().String()
	deposit.CreatedAt = time.Now()

	query := `INSERT INTO bid_deposits (id, user_id, auction_id, amount, status, created_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(ctx, query, deposit.ID, deposit.UserID, deposit.AuctionID, deposit.Amount, deposit.Status, deposit.CreatedAt)
	return err
}

func (r *repository) GetDeposit(ctx context.Context, userID, auctionID string) (*BidDeposit, error) {
	query := `SELECT id, user_id, auction_id, amount, status, created_at FROM bid_deposits WHERE user_id = $1 AND auction_id = $2 AND status = 'ACTIVE'`

	var d BidDeposit
	err := r.db.QueryRow(ctx, query, userID, auctionID).Scan(&d.ID, &d.UserID, &d.AuctionID, &d.Amount, &d.Status, &d.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &d, nil
}

func (r *repository) UpdateDepositStatus(ctx context.Context, id, status string) error {
	query := `UPDATE bid_deposits SET status = $1 WHERE id = $2`
	_, err := r.db.Exec(ctx, query, status, id)
	return err
}

func (r *repository) GetUserBidsForAuction(ctx context.Context, userID, auctionID string) ([]Bid, error) {
	query := `SELECT id, auction_id, user_id, amount, created_at FROM bids WHERE user_id = $1 AND auction_id = $2 ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query, userID, auctionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bids []Bid
	for rows.Next() {
		var b Bid
		if err := rows.Scan(&b.ID, &b.AuctionID, &b.UserID, &b.Amount, &b.CreatedAt); err != nil {
			return nil, err
		}
		bids = append(bids, b)
	}
	return bids, nil
}

// PlaceBidAtomic places a bid atomically using a database transaction with SELECT FOR UPDATE
// to prevent race conditions. It locks the auction row, validates the bid amount against
// the current price + minimum step, inserts the bid, and updates the auction's current_price
// and winner_id within a single transaction.
// Returns ErrPriceChanged if the bid amount is insufficient after acquiring the lock.
func (r *repository) PlaceBidAtomic(ctx context.Context, auctionID string, userID string, amount float64) (*Bid, float64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Lock the auction row with SELECT FOR UPDATE
	var auc struct {
		CurrentPrice float64
		MinimumStep  float64
		Status       string
		EndTime      time.Time
	}
	lockQuery := `
		SELECT current_price, minimum_step, status, end_time
		FROM auctions WHERE id = $1 FOR UPDATE
	`
	err = tx.QueryRow(ctx, lockQuery, auctionID).Scan(
		&auc.CurrentPrice, &auc.MinimumStep, &auc.Status, &auc.EndTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, 0, appErrors.ErrAuctionNotFound
		}
		return nil, 0, fmt.Errorf("failed to lock auction row: %w", err)
	}

	// Validate auction is still active
	if auc.Status != auction.AuctionStatusActive {
		return nil, 0, appErrors.ErrAuctionNotActive
	}

	// Validate auction hasn't ended
	if time.Now().After(auc.EndTime) {
		return nil, 0, appErrors.ErrAuctionEnded
	}

	// Validate bid amount >= current_price + minimum_step
	minimumBid := auc.CurrentPrice + auc.MinimumStep
	if amount < minimumBid {
		return nil, 0, appErrors.ErrPriceChanged
	}

	// Insert the bid
	bid := &Bid{
		ID:        uuid.New().String(),
		AuctionID: auctionID,
		UserID:    userID,
		Amount:    amount,
		CreatedAt: time.Now(),
	}

	insertQuery := `INSERT INTO bids (id, auction_id, user_id, amount, created_at) VALUES ($1, $2, $3, $4, $5)`
	_, err = tx.Exec(ctx, insertQuery, bid.ID, bid.AuctionID, bid.UserID, bid.Amount, bid.CreatedAt)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to insert bid: %w", err)
	}

	// Update auction current_price and winner_id
	updateQuery := `UPDATE auctions SET current_price = $1, winner_id = $2, updated_at = $3 WHERE id = $4`
	_, err = tx.Exec(ctx, updateQuery, amount, userID, time.Now(), auctionID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to update auction: %w", err)
	}

	// Commit the transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return bid, amount, nil
}
