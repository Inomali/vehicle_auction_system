package admin

import "time"

type AuditLog struct {
	ID         string    `json:"id" db:"id"`
	UserID     string    `json:"user_id" db:"user_id"`
	Action     string    `json:"action" db:"action"`
	EntityType string    `json:"entity_type" db:"entity_type"`
	EntityID   string    `json:"entity_id" db:"entity_id"`
	OldData    string    `json:"old_data" db:"old_data"`
	NewData    string    `json:"new_data" db:"new_data"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type DashboardStats struct {
	TotalUsers      int64   `json:"total_users"`
	TotalAuctions   int64   `json:"total_auctions"`
	ActiveAuctions  int64   `json:"active_auctions"`
	TotalBids       int64   `json:"total_bids"`
	TotalRevenue    float64 `json:"total_revenue"`
	TodayNewUsers   int64   `json:"today_new_users"`
	TodayNewBids    int64   `json:"today_new_bids"`
	SoldPlates      int64   `json:"sold_plates"`
}

type AdminUser struct {
	ID            string    `json:"id"`
	FullName      string    `json:"full_name"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	Role          string    `json:"role"`
	Status        string    `json:"status"`
	EmailVerified bool      `json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
}

type AdminAuction struct {
	ID            string    `json:"id"`
	PlateNumber   string    `json:"plate_number"`
	StartingPrice float64   `json:"starting_price"`
	CurrentPrice  float64   `json:"current_price"`
	Status        string    `json:"status"`
	BidCount      int       `json:"bid_count"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	CreatedAt     time.Time `json:"created_at"`
}

type AdminPayment struct {
	ID        string    `json:"id"`
	UserEmail string    `json:"user_email"`
	Amount    float64   `json:"amount"`
	Provider  string    `json:"provider"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type SellerApplication struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
