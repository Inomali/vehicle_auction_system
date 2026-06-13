package payment

import (
	"context"
	"time"

	"vehicle_auction_system/internal/auction"
	"vehicle_auction_system/internal/notification"
	"vehicle_auction_system/pkg/logger"
)

// SchedulerService handles payment deadline background jobs.
type SchedulerService struct {
	auctionRepo auction.Repository
	notifSvc    notification.Service
}

// NewSchedulerService creates a new payment scheduler service.
func NewSchedulerService(auctionRepo auction.Repository, notifSvc notification.Service) *SchedulerService {
	return &SchedulerService{
		auctionRepo: auctionRepo,
		notifSvc:    notifSvc,
	}
}

// CheckPaymentDeadlines finds expired winners and applies second winner fallback.
// Runs every 5 minutes.
func (s *SchedulerService) CheckPaymentDeadlines(ctx context.Context) error {
	// Find expired winners
	expiredWinners, err := s.auctionRepo.GetExpiredWinners(ctx)
	if err != nil {
		logger.Log.Errorf("Failed to get expired winners: %v", err)
		return err
	}

	for _, winner := range expiredWinners {
		// Mark as EXPIRED
		if err := s.auctionRepo.UpdateWinnerStatus(ctx, winner.AuctionID, auction.WinnerStatusExpired); err != nil {
			logger.Log.Errorf("Failed to expire winner for auction %s: %v", winner.AuctionID, err)
			continue
		}

		// Notify expired winner
		_ = s.notifSvc.Create(ctx, &notification.CreateNotificationRequest{
			UserID:  winner.UserID,
			Title:   "To'lov muddati o'tdi",
			Message: "Payment deadline passed. Your auction win has been forfeited.",
			Type:    notification.TypePayment,
		})

		// Second winner fallback (max 1 time)
		if winner.FallbackCount >= 1 {
			logger.Log.Infof("Auction %s: max fallback reached, no second winner", winner.AuctionID)
			continue
		}

		// Find next highest bid from a different user
		amount, userID, err := s.auctionRepo.GetSecondHighestBid(ctx, winner.AuctionID, winner.UserID)
		if err != nil {
			logger.Log.Errorf("Failed to find second winner for auction %s: %v", winner.AuctionID, err)
			continue
		}

		if amount == nil || userID == nil {
			logger.Log.Infof("Auction %s: no eligible second winner", winner.AuctionID)
			continue
		}

		// Create new winner record
		newWinner := &auction.AuctionWinner{
			AuctionID:       winner.AuctionID,
			UserID:          *userID,
			WinningAmount:   *amount,
			PaymentDeadline: time.Now().Add(24 * time.Hour),
			Status:          auction.WinnerStatusWaitingPayment,
			FallbackCount:   winner.FallbackCount + 1,
		}

		if err := s.auctionRepo.CreateWinner(ctx, newWinner); err != nil {
			logger.Log.Errorf("Failed to create second winner for auction %s: %v", winner.AuctionID, err)
			continue
		}

		// Notify second winner
		_ = s.notifSvc.Create(ctx, &notification.CreateNotificationRequest{
			UserID:  *userID,
			Title:   "Tabriklaymiz!",
			Message: "Congratulations! You won auction",
			Type:    notification.TypeWinner,
		})

		logger.Log.Infof("Auction %s: second winner selected (user %s, amount %.2f)", winner.AuctionID, *userID, *amount)
	}

	return nil
}
