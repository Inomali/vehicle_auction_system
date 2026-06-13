package auction

import (
	"context"
	"time"

	"vehicle_auction_system/configs"
	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/pkg/logger"
)

type Service interface {
	Create(ctx context.Context, req *CreateAuctionRequest) (*AuctionResponse, error)
	GetByID(ctx context.Context, id string) (*AuctionResponse, error)
	Update(ctx context.Context, id string, req *UpdateAuctionRequest) (*AuctionResponse, error)
	List(ctx context.Context, req *AuctionListRequest) ([]AuctionResponse, int64, error)
	ScheduleAuction(ctx context.Context, id string) error
	StartAuction(ctx context.Context, id string) error
	CancelAuction(ctx context.Context, id string) error
	EndAuction(ctx context.Context, id string) error
	ProcessEndedAuctions(ctx context.Context) error
}

type service struct {
	repo Repository
	cfg  *configs.Config
}

func NewService(repo Repository, cfg *configs.Config) Service {
	return &service{repo: repo, cfg: cfg}
}

func (s *service) Create(ctx context.Context, req *CreateAuctionRequest) (*AuctionResponse, error) {
	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		return nil, appErrors.BadRequest("Invalid start_time format, use RFC3339")
	}

	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		return nil, appErrors.BadRequest("Invalid end_time format, use RFC3339")
	}

	if endTime.Before(startTime) {
		return nil, appErrors.BadRequest("end_time must be after start_time")
	}

	auction := &Auction{
		PlateID:       req.PlateID,
		StartingPrice: req.StartingPrice,
		CurrentPrice:  req.StartingPrice,
		MinimumStep:   req.MinimumStep,
		StartTime:     startTime,
		EndTime:       endTime,
		Status:        AuctionStatusDraft,
	}

	if err := s.repo.Create(ctx, auction); err != nil {
		logger.Log.Errorf("Failed to create auction: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	bidCount, _ := s.repo.GetBidCount(ctx, auction.ID)
	return ToAuctionResponse(auction, bidCount), nil
}

func (s *service) ScheduleAuction(ctx context.Context, id string) error {
	auction, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get auction: %v", err)
		return appErrors.ErrInternalServer
	}
	if auction == nil {
		return appErrors.ErrAuctionNotFound
	}

	if auction.Status != AuctionStatusDraft {
		return appErrors.BadRequest("Can only schedule draft auctions")
	}

	if auction.StartTime.Before(time.Now()) {
		return appErrors.BadRequest("Start time must be in the future")
	}

	return s.repo.UpdateStatus(ctx, id, AuctionStatusScheduled)
}

func (s *service) GetByID(ctx context.Context, id string) (*AuctionResponse, error) {
	auction, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get auction: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if auction == nil {
		return nil, appErrors.ErrAuctionNotFound
	}

	bidCount, _ := s.repo.GetBidCount(ctx, auction.ID)
	return ToAuctionResponse(auction, bidCount), nil
}

func (s *service) Update(ctx context.Context, id string, req *UpdateAuctionRequest) (*AuctionResponse, error) {
	auction, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get auction: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if auction == nil {
		return nil, appErrors.ErrAuctionNotFound
	}

	if auction.Status != AuctionStatusDraft {
		return nil, appErrors.BadRequest("Can only update draft auctions")
	}

	if req.StartingPrice > 0 {
		auction.StartingPrice = req.StartingPrice
		auction.CurrentPrice = req.StartingPrice
	}
	if req.MinimumStep > 0 {
		auction.MinimumStep = req.MinimumStep
	}
	if req.StartTime != "" {
		t, err := time.Parse(time.RFC3339, req.StartTime)
		if err != nil {
			return nil, appErrors.BadRequest("Invalid start_time format")
		}
		auction.StartTime = t
	}
	if req.EndTime != "" {
		t, err := time.Parse(time.RFC3339, req.EndTime)
		if err != nil {
			return nil, appErrors.BadRequest("Invalid end_time format")
		}
		auction.EndTime = t
	}

	if err := s.repo.Update(ctx, auction); err != nil {
		logger.Log.Errorf("Failed to update auction: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	bidCount, _ := s.repo.GetBidCount(ctx, auction.ID)
	return ToAuctionResponse(auction, bidCount), nil
}

func (s *service) List(ctx context.Context, req *AuctionListRequest) ([]AuctionResponse, int64, error) {
	auctions, total, err := s.repo.List(ctx, req)
	if err != nil {
		logger.Log.Errorf("Failed to list auctions: %v", err)
		return nil, 0, appErrors.ErrInternalServer
	}

	var responses []AuctionResponse
	for _, a := range auctions {
		bidCount, _ := s.repo.GetBidCount(ctx, a.ID)
		responses = append(responses, *ToAuctionResponse(&a, bidCount))
	}

	return responses, total, nil
}

func (s *service) StartAuction(ctx context.Context, id string) error {
	auction, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get auction: %v", err)
		return appErrors.ErrInternalServer
	}
	if auction == nil {
		return appErrors.ErrAuctionNotFound
	}

	if auction.Status != AuctionStatusDraft && auction.Status != AuctionStatusScheduled {
		return appErrors.BadRequest("Can only start draft or scheduled auctions")
	}

	return s.repo.UpdateStatus(ctx, id, AuctionStatusActive)
}

func (s *service) CancelAuction(ctx context.Context, id string) error {
	auction, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get auction: %v", err)
		return appErrors.ErrInternalServer
	}
	if auction == nil {
		return appErrors.ErrAuctionNotFound
	}

	if auction.Status == AuctionStatusEnded {
		return appErrors.BadRequest("Cannot cancel ended auction")
	}

	return s.repo.UpdateStatus(ctx, id, AuctionStatusCancelled)
}

func (s *service) EndAuction(ctx context.Context, id string) error {
	auction, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get auction: %v", err)
		return appErrors.ErrInternalServer
	}
	if auction == nil {
		return appErrors.ErrAuctionNotFound
	}

	if auction.Status != AuctionStatusActive {
		return appErrors.BadRequest("Can only end active auctions")
	}

	// Set status to ended
	if err := s.repo.UpdateStatus(ctx, id, AuctionStatusEnded); err != nil {
		return appErrors.ErrInternalServer
	}

	return nil
}

func (s *service) ProcessEndedAuctions(ctx context.Context) error {
	auctions, err := s.repo.GetEndedAuctions(ctx)
	if err != nil {
		logger.Log.Errorf("Failed to get ended auctions: %v", err)
		return err
	}

	for _, auction := range auctions {
		if err := s.repo.UpdateStatus(ctx, auction.ID, AuctionStatusEnded); err != nil {
			logger.Log.Errorf("Failed to end auction %s: %v", auction.ID, err)
			continue
		}

		// If there's a winner, create winner record
		if auction.WinnerID != nil {
			winner := &AuctionWinner{
				AuctionID:       auction.ID,
				UserID:          *auction.WinnerID,
				WinningAmount:   auction.CurrentPrice,
				PaymentDeadline: time.Now().Add(24 * time.Hour),
				Status:          WinnerStatusWaitingPayment,
			}
			if err := s.repo.CreateWinner(ctx, winner); err != nil {
				logger.Log.Errorf("Failed to create winner for auction %s: %v", auction.ID, err)
			}
		}
	}

	return nil
}
