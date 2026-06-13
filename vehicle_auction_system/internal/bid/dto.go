package bid

import "time"

type PlaceBidRequest struct {
	AuctionID string  `json:"auction_id" validate:"required"`
	Amount    float64 `json:"amount" validate:"required,gt=0"`
}

type PayDepositRequest struct {
	AuctionID string `json:"auction_id" validate:"required"`
}

type BidResponse struct {
	ID        string  `json:"id"`
	AuctionID string  `json:"auction_id"`
	UserID    string  `json:"user_id"`
	Amount    float64 `json:"amount"`
	CreatedAt string  `json:"created_at"`
}

type BidListRequest struct {
	AuctionID string `form:"auction_id" json:"auction_id"`
	Page      int    `form:"page" json:"page"`
	PerPage   int    `form:"per_page" json:"per_page"`
}

func ToBidResponse(b *Bid) *BidResponse {
	return &BidResponse{
		ID:        b.ID,
		AuctionID: b.AuctionID,
		UserID:    b.UserID,
		Amount:    b.Amount,
		CreatedAt: b.CreatedAt.Format(time.RFC3339),
	}
}
