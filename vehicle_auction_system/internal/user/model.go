package user

import "time"

type UserProfile struct {
	ID            string     `json:"id" db:"id"`
	FullName      string     `json:"full_name" db:"full_name"`
	Email         string     `json:"email" db:"email"`
	Phone         string     `json:"phone" db:"phone"`
	Role          string     `json:"role" db:"role"`
	Status        string     `json:"status" db:"status"`
	EmailVerified bool       `json:"email_verified" db:"email_verified"`
	PhoneVerified bool       `json:"phone_verified" db:"phone_verified"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

type UserDocument struct {
	ID             string    `json:"id" db:"id"`
	UserID         string    `json:"user_id" db:"user_id"`
	PassportSeries string    `json:"passport_series" db:"passport_series"`
	PassportNumber string    `json:"passport_number" db:"passport_number"`
	PINFL          string    `json:"pinfl" db:"pinfl"`
	FrontImage     string    `json:"front_image" db:"front_image"`
	BackImage      string    `json:"back_image" db:"back_image"`
	Status         string    `json:"status" db:"status"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// Document statuses
const (
	DocStatusPending  = "PENDING"
	DocStatusApproved = "APPROVED"
	DocStatusRejected = "REJECTED"
)

type FavoriteAuction struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	AuctionID string    `json:"auction_id" db:"auction_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
