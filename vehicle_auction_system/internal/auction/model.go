package auction

import "time"

type Auction struct {
	ID            string    `json:"id" db:"id"`
	PlateID       string    `json:"plate_id" db:"plate_id"`
	SellerID      *string   `json:"seller_id" db:"seller_id"`
	StartingPrice float64   `json:"starting_price" db:"starting_price"`
	CurrentPrice  float64   `json:"current_price" db:"current_price"`
	MinimumStep   float64   `json:"minimum_step" db:"minimum_step"`
	StartTime     time.Time `json:"start_time" db:"start_time"`
	EndTime       time.Time `json:"end_time" db:"end_time"`
	WinnerID      *string   `json:"winner_id" db:"winner_id"`
	Status        string    `json:"status" db:"status"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type AuctionWinner struct {
	ID              string    `json:"id" db:"id"`
	AuctionID       string    `json:"auction_id" db:"auction_id"`
	UserID          string    `json:"user_id" db:"user_id"`
	WinningAmount   float64   `json:"winning_amount" db:"winning_amount"`
	PaymentDeadline time.Time `json:"payment_deadline" db:"payment_deadline"`
	Status          string    `json:"status" db:"status"`
	FallbackCount   int       `json:"fallback_count" db:"fallback_count"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// Auction statuses
const (
	AuctionStatusDraft     = "DRAFT"
	AuctionStatusScheduled = "SCHEDULED"
	AuctionStatusActive    = "ACTIVE"
	AuctionStatusEnded     = "ENDED"
	AuctionStatusPaid      = "PAID"
	AuctionStatusCancelled = "CANCELLED"
)

// Winner statuses
const (
	WinnerStatusWaitingPayment = "WAITING_PAYMENT"
	WinnerStatusPaid           = "PAID"
	WinnerStatusExpired        = "EXPIRED"
)
