package payment

import "time"

type Payment struct {
	ID                string     `json:"id" db:"id"`
	AuctionID         string     `json:"auction_id" db:"auction_id"`
	UserID            string     `json:"user_id" db:"user_id"`
	Amount            float64    `json:"amount" db:"amount"`
	Provider          string     `json:"provider" db:"provider"`
	ProviderPaymentID string     `json:"provider_payment_id" db:"provider_payment_id"`
	Status            string     `json:"status" db:"status"`
	PaidAt            *time.Time `json:"paid_at" db:"paid_at"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
}

type PaymentTransaction struct {
	ID           string    `json:"id" db:"id"`
	PaymentID    string    `json:"payment_id" db:"payment_id"`
	RequestData  string    `json:"request_data" db:"request_data"`
	ResponseData string    `json:"response_data" db:"response_data"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// Providers
const (
	ProviderPayme = "PAYME"
	ProviderClick = "CLICK"
	ProviderUzum  = "UZUM"
)

// Payment statuses
const (
	PaymentStatusPending = "PENDING"
	PaymentStatusSuccess = "SUCCESS"
	PaymentStatusFailed  = "FAILED"
	PaymentStatusRefund  = "REFUNDED"
)
