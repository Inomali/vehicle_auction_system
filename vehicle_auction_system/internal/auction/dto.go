package auction

import "time"

type CreateAuctionRequest struct {
	PlateID       string  `json:"plate_id" validate:"required"`
	StartingPrice float64 `json:"starting_price" validate:"required,gt=0"`
	MinimumStep   float64 `json:"minimum_step" validate:"required,gt=0"`
	StartTime     string  `json:"start_time" validate:"required"`
	EndTime       string  `json:"end_time" validate:"required"`
}

type UpdateAuctionRequest struct {
	StartingPrice float64 `json:"starting_price"`
	MinimumStep   float64 `json:"minimum_step"`
	StartTime     string  `json:"start_time"`
	EndTime       string  `json:"end_time"`
	Status        string  `json:"status"`
}

type AuctionListRequest struct {
	Page     int     `form:"page" json:"page"`
	PerPage  int     `form:"per_page" json:"per_page"`
	Status   string  `form:"status" json:"status"`
	Region   string  `form:"region" json:"region"`
	MinPrice float64 `form:"min_price" json:"min_price"`
	MaxPrice float64 `form:"max_price" json:"max_price"`
}

type AuctionResponse struct {
	ID               string  `json:"id"`
	PlateID          string  `json:"plate_id"`
	StartingPrice    float64 `json:"starting_price"`
	CurrentPrice     float64 `json:"current_price"`
	MinimumStep      float64 `json:"minimum_step"`
	StartTime        string  `json:"start_time"`
	EndTime          string  `json:"end_time"`
	WinnerID         *string `json:"winner_id,omitempty"`
	Status           string  `json:"status"`
	BidCount         int     `json:"bid_count"`
	RemainingSeconds int64   `json:"remaining_seconds"`
	CreatedAt        string  `json:"created_at"`
}

type AuctionDetailResponse struct {
	AuctionResponse
	PlateNumber string `json:"plate_number,omitempty"`
	RegionName  string `json:"region_name,omitempty"`
}

func ToAuctionResponse(a *Auction, bidCount int) *AuctionResponse {
	remaining := int64(0)
	if a.Status == AuctionStatusActive {
		remaining = int64(time.Until(a.EndTime).Seconds())
		if remaining < 0 {
			remaining = 0
		}
	}

	return &AuctionResponse{
		ID:               a.ID,
		PlateID:          a.PlateID,
		StartingPrice:    a.StartingPrice,
		CurrentPrice:     a.CurrentPrice,
		MinimumStep:      a.MinimumStep,
		StartTime:        a.StartTime.Format(time.RFC3339),
		EndTime:          a.EndTime.Format(time.RFC3339),
		WinnerID:         a.WinnerID,
		Status:           a.Status,
		BidCount:         bidCount,
		RemainingSeconds: remaining,
		CreatedAt:        a.CreatedAt.Format(time.RFC3339),
	}
}
