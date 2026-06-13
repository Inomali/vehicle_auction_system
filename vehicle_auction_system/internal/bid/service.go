package bid

import (
	"context"
	"time"

	"vehicle_auction_system/configs"
	"vehicle_auction_system/internal/auction"
	"vehicle_auction_system/internal/notification"
	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/internal/user"
	"vehicle_auction_system/pkg/logger"
	ws "vehicle_auction_system/pkg/websocket"
)

type Service interface {
	PlaceBid(ctx context.Context, userID string, req *PlaceBidRequest) (*BidResponse, error)
	GetBidsByAuction(ctx context.Context, req *BidListRequest) ([]BidResponse, int64, error)
	GetMyBids(ctx context.Context, userID string, page, perPage int) ([]BidResponse, int64, error)
	PayDeposit(ctx context.Context, userID string, req *PayDepositRequest) error
}

type service struct {
	repo        Repository
	auctionRepo auction.Repository
	userRepo    user.Repository
	notifSvc    notification.Service
	hub         *ws.Hub
	cfg         *configs.Config
}

func NewService(repo Repository, auctionRepo auction.Repository, userRepo user.Repository, notifSvc notification.Service, hub *ws.Hub, cfg *configs.Config) Service {
	return &service{
		repo:        repo,
		auctionRepo: auctionRepo,
		userRepo:    userRepo,
		notifSvc:    notifSvc,
		hub:         hub,
		cfg:         cfg,
	}
}

func (s *service) PlaceBid(ctx context.Context, userID string, req *PlaceBidRequest) (*BidResponse, error) {
	// Check passport verification
	doc, err := s.userRepo.GetDocumentByUserID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to check passport: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if doc == nil || doc.Status != user.DocStatusApproved {
		return nil, appErrors.BadRequest("Passport verification is required before placing bids")
	}

	// Check deposit
	deposit, err := s.repo.GetDeposit(ctx, userID, req.AuctionID)
	if err != nil {
		logger.Log.Errorf("Failed to get deposit: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if deposit == nil {
		return nil, appErrors.ErrInsufficientDeposit
	}

	// Check user is not bidding against themselves (last bidder)
	lastBid, err := s.repo.GetLastBid(ctx, req.AuctionID)
	if err != nil {
		logger.Log.Errorf("Failed to get last bid: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if lastBid != nil && lastBid.UserID == userID {
		return nil, appErrors.ErrSelfBid
	}

	// Place bid atomically — locks auction row, re-validates bid amount,
	// inserts bid, updates current_price and winner_id in a single transaction.
	// Returns ErrPriceChanged (409) if the bid amount is no longer sufficient.
	bid, currentPrice, err := s.repo.PlaceBidAtomic(ctx, req.AuctionID, userID, req.Amount)
	if err != nil {
		// Let known domain errors (ErrPriceChanged, ErrAuctionNotActive, etc.) bubble up
		if appErr, ok := err.(*appErrors.AppError); ok {
			return nil, appErr
		}
		logger.Log.Errorf("Failed to place bid atomically: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	// Notify previous highest bidder (outbid notification)
	if lastBid != nil && lastBid.UserID != userID {
		_ = s.notifSvc.Create(ctx, &notification.CreateNotificationRequest{
			UserID:  lastBid.UserID,
			Title:   "Sizni ortda qoldirdilar",
			Message: "Someone outbid you",
			Type:    notification.TypeNewBid,
		})
	}

	// Auction extension logic: if bid is within last N minutes, extend
	auc, err := s.auctionRepo.GetByID(ctx, req.AuctionID)
	if err == nil && auc != nil {
		threshold := time.Duration(s.cfg.Auction.ExtensionThresholdMinutes) * time.Minute
		if time.Until(auc.EndTime) <= threshold {
			extension := time.Duration(s.cfg.Auction.ExtensionMinutes) * time.Minute
			newEndTime := auc.EndTime.Add(extension)
			if err := s.auctionRepo.ExtendEndTime(ctx, req.AuctionID, newEndTime); err != nil {
				logger.Log.Errorf("Failed to extend auction: %v", err)
			} else {
				// Broadcast extension
				s.hub.BroadcastToRoom(req.AuctionID, &ws.Message{
					Type: "AUCTION_EXTENDED",
					Payload: map[string]interface{}{
						"auction_id":   req.AuctionID,
						"new_end_time": newEndTime.Format(time.RFC3339),
					},
				})
			}
		}
	}

	// Broadcast new bid via WebSocket
	s.hub.BroadcastToRoom(req.AuctionID, &ws.Message{
		Type: "NEW_BID",
		Payload: map[string]interface{}{
			"bid_id":        bid.ID,
			"auction_id":    bid.AuctionID,
			"user_id":       bid.UserID,
			"amount":        bid.Amount,
			"current_price": currentPrice,
			"created_at":    bid.CreatedAt.Format(time.RFC3339),
		},
	})

	return ToBidResponse(bid), nil
}

func (s *service) GetBidsByAuction(ctx context.Context, req *BidListRequest) ([]BidResponse, int64, error) {
	bids, total, err := s.repo.GetByAuctionID(ctx, req.AuctionID, req.Page, req.PerPage)
	if err != nil {
		logger.Log.Errorf("Failed to get bids: %v", err)
		return nil, 0, appErrors.ErrInternalServer
	}

	var responses []BidResponse
	for _, b := range bids {
		responses = append(responses, *ToBidResponse(&b))
	}

	return responses, total, nil
}

func (s *service) PayDeposit(ctx context.Context, userID string, req *PayDepositRequest) error {
	// Check passport verification
	doc, err := s.userRepo.GetDocumentByUserID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to check passport: %v", err)
		return appErrors.ErrInternalServer
	}
	if doc == nil || doc.Status != user.DocStatusApproved {
		return appErrors.BadRequest("Passport verification is required before paying deposit")
	}

	// Check if deposit already exists
	existing, err := s.repo.GetDeposit(ctx, userID, req.AuctionID)
	if err != nil {
		logger.Log.Errorf("Failed to check deposit: %v", err)
		return appErrors.ErrInternalServer
	}
	if existing != nil {
		return appErrors.BadRequest("Deposit already paid")
	}

	// Check auction exists and is active
	auc, err := s.auctionRepo.GetByID(ctx, req.AuctionID)
	if err != nil {
		logger.Log.Errorf("Failed to get auction: %v", err)
		return appErrors.ErrInternalServer
	}
	if auc == nil {
		return appErrors.ErrAuctionNotFound
	}
	if auc.Status != auction.AuctionStatusActive {
		return appErrors.ErrAuctionNotActive
	}

	deposit := &BidDeposit{
		UserID:    userID,
		AuctionID: req.AuctionID,
		Amount:    s.cfg.Auction.BidDepositAmount,
		Status:    DepositStatusActive,
	}

	if err := s.repo.CreateDeposit(ctx, deposit); err != nil {
		logger.Log.Errorf("Failed to create deposit: %v", err)
		return appErrors.ErrInternalServer
	}

	return nil
}

func (s *service) GetMyBids(ctx context.Context, userID string, page, perPage int) ([]BidResponse, int64, error) {
	bids, total, err := s.repo.GetByUserID(ctx, userID, page, perPage)
	if err != nil {
		logger.Log.Errorf("Failed to get user bids: %v", err)
		return nil, 0, appErrors.ErrInternalServer
	}

	var responses []BidResponse
	for _, b := range bids {
		responses = append(responses, *ToBidResponse(&b))
	}

	return responses, total, nil
}
