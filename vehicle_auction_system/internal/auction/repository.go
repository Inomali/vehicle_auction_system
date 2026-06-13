package auction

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
	Create(ctx context.Context, auction *Auction) error
	GetByID(ctx context.Context, id string) (*Auction, error)
	Update(ctx context.Context, auction *Auction) error
	List(ctx context.Context, req *AuctionListRequest) ([]Auction, int64, error)
	UpdateStatus(ctx context.Context, id, status string) error
	UpdateCurrentPrice(ctx context.Context, id string, price float64) error
	SetWinner(ctx context.Context, auctionID, winnerID string) error
	ExtendEndTime(ctx context.Context, id string, newEndTime time.Time) error
	GetActiveAuctionsEndingSoon(ctx context.Context) ([]Auction, error)
	GetEndedAuctions(ctx context.Context) ([]Auction, error)
	GetScheduledAuctionsToStart(ctx context.Context) ([]Auction, error)
	CreateWinner(ctx context.Context, winner *AuctionWinner) error
	GetWinnerByAuctionID(ctx context.Context, auctionID string) (*AuctionWinner, error)
	UpdateWinnerStatus(ctx context.Context, auctionID, status string) error
	GetExpiredWinners(ctx context.Context) ([]AuctionWinner, error)
	GetSecondHighestBid(ctx context.Context, auctionID, excludeUserID string) (*float64, *string, error)
	GetBidCount(ctx context.Context, auctionID string) (int, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, auction *Auction) error {
	auction.ID = uuid.New().String()
	auction.CreatedAt = time.Now()
	auction.UpdatedAt = time.Now()

	query := `
		INSERT INTO auctions (id, plate_id, starting_price, current_price, minimum_step, start_time, end_time, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.Exec(ctx, query,
		auction.ID, auction.PlateID, auction.StartingPrice, auction.CurrentPrice,
		auction.MinimumStep, auction.StartTime, auction.EndTime, auction.Status,
		auction.CreatedAt, auction.UpdatedAt,
	)
	return err
}

func (r *repository) GetByID(ctx context.Context, id string) (*Auction, error) {
	query := `
		SELECT id, plate_id, starting_price, current_price, minimum_step, start_time, end_time, winner_id, status, created_at, updated_at
		FROM auctions WHERE id = $1
	`

	var auction Auction
	err := r.db.QueryRow(ctx, query, id).Scan(
		&auction.ID, &auction.PlateID, &auction.StartingPrice, &auction.CurrentPrice,
		&auction.MinimumStep, &auction.StartTime, &auction.EndTime, &auction.WinnerID,
		&auction.Status, &auction.CreatedAt, &auction.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &auction, nil
}

func (r *repository) Update(ctx context.Context, auction *Auction) error {
	auction.UpdatedAt = time.Now()
	query := `
		UPDATE auctions SET starting_price = $1, current_price = $2, minimum_step = $3,
		start_time = $4, end_time = $5, status = $6, updated_at = $7
		WHERE id = $8
	`
	_, err := r.db.Exec(ctx, query,
		auction.StartingPrice, auction.CurrentPrice, auction.MinimumStep,
		auction.StartTime, auction.EndTime, auction.Status, auction.UpdatedAt, auction.ID,
	)
	return err
}

func (r *repository) List(ctx context.Context, req *AuctionListRequest) ([]Auction, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage < 1 {
		req.PerPage = 20
	}

	baseQuery := `FROM auctions a`
	whereClause := ` WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	// Join plates for region filter
	if req.Region != "" {
		baseQuery += ` JOIN plates p ON a.plate_id = p.id JOIN regions r ON p.region_id = r.id`
		whereClause += fmt.Sprintf(" AND r.code = $%d", argIdx)
		args = append(args, req.Region)
		argIdx++
	}

	if req.Status != "" {
		whereClause += fmt.Sprintf(" AND a.status = $%d", argIdx)
		args = append(args, req.Status)
		argIdx++
	}
	if req.MinPrice > 0 {
		whereClause += fmt.Sprintf(" AND a.current_price >= $%d", argIdx)
		args = append(args, req.MinPrice)
		argIdx++
	}
	if req.MaxPrice > 0 {
		whereClause += fmt.Sprintf(" AND a.current_price <= $%d", argIdx)
		args = append(args, req.MaxPrice)
		argIdx++
	}

	var total int64
	countQuery := "SELECT COUNT(*) " + baseQuery + whereClause
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PerPage
	listQuery := fmt.Sprintf(
		"SELECT a.id, a.plate_id, a.starting_price, a.current_price, a.minimum_step, a.start_time, a.end_time, a.winner_id, a.status, a.created_at, a.updated_at %s%s ORDER BY a.created_at DESC LIMIT $%d OFFSET $%d",
		baseQuery, whereClause, argIdx, argIdx+1,
	)
	args = append(args, req.PerPage, offset)

	rows, err := r.db.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var auctions []Auction
	for rows.Next() {
		var a Auction
		if err := rows.Scan(
			&a.ID, &a.PlateID, &a.StartingPrice, &a.CurrentPrice,
			&a.MinimumStep, &a.StartTime, &a.EndTime, &a.WinnerID,
			&a.Status, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		auctions = append(auctions, a)
	}

	return auctions, total, nil
}

func (r *repository) UpdateStatus(ctx context.Context, id, status string) error {
	query := `UPDATE auctions SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, status, time.Now(), id)
	return err
}

func (r *repository) UpdateCurrentPrice(ctx context.Context, id string, price float64) error {
	query := `UPDATE auctions SET current_price = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, price, time.Now(), id)
	return err
}

func (r *repository) SetWinner(ctx context.Context, auctionID, winnerID string) error {
	query := `UPDATE auctions SET winner_id = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, winnerID, time.Now(), auctionID)
	return err
}

func (r *repository) ExtendEndTime(ctx context.Context, id string, newEndTime time.Time) error {
	query := `UPDATE auctions SET end_time = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, newEndTime, time.Now(), id)
	return err
}

func (r *repository) GetActiveAuctionsEndingSoon(ctx context.Context) ([]Auction, error) {
	query := `
		SELECT id, plate_id, starting_price, current_price, minimum_step, start_time, end_time, winner_id, status, created_at, updated_at
		FROM auctions WHERE status = 'ACTIVE' AND end_time <= NOW()
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var auctions []Auction
	for rows.Next() {
		var a Auction
		if err := rows.Scan(
			&a.ID, &a.PlateID, &a.StartingPrice, &a.CurrentPrice,
			&a.MinimumStep, &a.StartTime, &a.EndTime, &a.WinnerID,
			&a.Status, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		auctions = append(auctions, a)
	}
	return auctions, nil
}

func (r *repository) GetEndedAuctions(ctx context.Context) ([]Auction, error) {
	query := `
		SELECT id, plate_id, starting_price, current_price, minimum_step, start_time, end_time, winner_id, status, created_at, updated_at
		FROM auctions WHERE status = 'ACTIVE' AND end_time <= NOW()
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var auctions []Auction
	for rows.Next() {
		var a Auction
		if err := rows.Scan(
			&a.ID, &a.PlateID, &a.StartingPrice, &a.CurrentPrice,
			&a.MinimumStep, &a.StartTime, &a.EndTime, &a.WinnerID,
			&a.Status, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		auctions = append(auctions, a)
	}
	return auctions, nil
}

func (r *repository) CreateWinner(ctx context.Context, winner *AuctionWinner) error {
	winner.ID = uuid.New().String()
	winner.CreatedAt = time.Now()

	query := `
		INSERT INTO auction_winners (id, auction_id, user_id, winning_amount, payment_deadline, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		winner.ID, winner.AuctionID, winner.UserID, winner.WinningAmount,
		winner.PaymentDeadline, winner.Status, winner.CreatedAt,
	)
	return err
}

func (r *repository) GetWinnerByAuctionID(ctx context.Context, auctionID string) (*AuctionWinner, error) {
	query := `
		SELECT id, auction_id, user_id, winning_amount, payment_deadline, status, created_at
		FROM auction_winners WHERE auction_id = $1
	`

	var winner AuctionWinner
	err := r.db.QueryRow(ctx, query, auctionID).Scan(
		&winner.ID, &winner.AuctionID, &winner.UserID, &winner.WinningAmount,
		&winner.PaymentDeadline, &winner.Status, &winner.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &winner, nil
}

func (r *repository) UpdateWinnerStatus(ctx context.Context, auctionID, status string) error {
	query := `UPDATE auction_winners SET status = $1 WHERE auction_id = $2`
	_, err := r.db.Exec(ctx, query, status, auctionID)
	return err
}

func (r *repository) GetBidCount(ctx context.Context, auctionID string) (int, error) {
	query := `SELECT COUNT(*) FROM bids WHERE auction_id = $1`
	var count int
	err := r.db.QueryRow(ctx, query, auctionID).Scan(&count)
	return count, err
}

func (r *repository) GetScheduledAuctionsToStart(ctx context.Context) ([]Auction, error) {
	query := `
		SELECT id, plate_id, starting_price, current_price, minimum_step, start_time, end_time, winner_id, status, created_at, updated_at
		FROM auctions WHERE status = 'SCHEDULED' AND start_time <= NOW()
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var auctions []Auction
	for rows.Next() {
		var a Auction
		if err := rows.Scan(
			&a.ID, &a.PlateID, &a.StartingPrice, &a.CurrentPrice,
			&a.MinimumStep, &a.StartTime, &a.EndTime, &a.WinnerID,
			&a.Status, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		auctions = append(auctions, a)
	}
	return auctions, nil
}

func (r *repository) GetExpiredWinners(ctx context.Context) ([]AuctionWinner, error) {
	query := `
		SELECT id, auction_id, user_id, winning_amount, payment_deadline, status, fallback_count, created_at
		FROM auction_winners WHERE status = 'WAITING_PAYMENT' AND payment_deadline < NOW()
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var winners []AuctionWinner
	for rows.Next() {
		var w AuctionWinner
		if err := rows.Scan(&w.ID, &w.AuctionID, &w.UserID, &w.WinningAmount, &w.PaymentDeadline, &w.Status, &w.FallbackCount, &w.CreatedAt); err != nil {
			return nil, err
		}
		winners = append(winners, w)
	}
	return winners, nil
}

func (r *repository) GetSecondHighestBid(ctx context.Context, auctionID, excludeUserID string) (*float64, *string, error) {
	query := `
		SELECT amount, user_id FROM bids
		WHERE auction_id = $1 AND user_id != $2
		ORDER BY amount DESC LIMIT 1
	`

	var amount float64
	var userID string
	err := r.db.QueryRow(ctx, query, auctionID, excludeUserID).Scan(&amount, &userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	return &amount, &userID, nil
}
