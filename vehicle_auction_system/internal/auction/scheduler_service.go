package auction

import (
	"context"
	"time"

	"vehicle_auction_system/internal/notification"
	"vehicle_auction_system/pkg/logger"
	ws "vehicle_auction_system/pkg/websocket"
)

// SchedulerService handles background auction jobs.
type SchedulerService struct {
	repo        Repository
	notifSvc    notification.Service
	hub         *ws.Hub
}

// NewSchedulerService creates a new auction scheduler service.
func NewSchedulerService(repo Repository, notifSvc notification.Service, hub *ws.Hub) *SchedulerService {
	return &SchedulerService{
		repo:     repo,
		notifSvc: notifSvc,
		hub:      hub,
	}
}

// StartScheduledAuctions transitions SCHEDULED auctions to ACTIVE when start_time has passed.
// Runs every 60 seconds.
func (s *SchedulerService) StartScheduledAuctions(ctx context.Context) error {
	auctions, err := s.repo.GetScheduledAuctionsToStart(ctx)
	if err != nil {
		logger.Log.Errorf("Failed to get scheduled auctions: %v", err)
		return err
	}

	for _, auc := range auctions {
		if err := s.repo.UpdateStatus(ctx, auc.ID, AuctionStatusActive); err != nil {
			logger.Log.Errorf("Failed to start auction %s: %v", auc.ID, err)
			continue
		}
		logger.Log.Infof("Auction %s started (SCHEDULED → ACTIVE)", auc.ID)
	}

	return nil
}

// FinishExpiredAuctions transitions ACTIVE auctions to ENDED when end_time has passed,
// selects winners, and sends notifications.
// Runs every 30 seconds.
func (s *SchedulerService) FinishExpiredAuctions(ctx context.Context) error {
	auctions, err := s.repo.GetEndedAuctions(ctx)
	if err != nil {
		logger.Log.Errorf("Failed to get ended auctions: %v", err)
		return err
	}

	for _, auc := range auctions {
		// Transition to ENDED
		if err := s.repo.UpdateStatus(ctx, auc.ID, AuctionStatusEnded); err != nil {
			logger.Log.Errorf("Failed to end auction %s: %v", auc.ID, err)
			continue
		}

		// Select winner (highest bid)
		if auc.WinnerID != nil {
			winner := &AuctionWinner{
				AuctionID:       auc.ID,
				UserID:          *auc.WinnerID,
				WinningAmount:   auc.CurrentPrice,
				PaymentDeadline: time.Now().Add(24 * time.Hour),
				Status:          WinnerStatusWaitingPayment,
				FallbackCount:   0,
			}
			if err := s.repo.CreateWinner(ctx, winner); err != nil {
				logger.Log.Errorf("Failed to create winner for auction %s: %v", auc.ID, err)
			} else {
				// Notify winner
				_ = s.notifSvc.Create(ctx, &notification.CreateNotificationRequest{
					UserID:  *auc.WinnerID,
					Title:   "Tabriklaymiz!",
					Message: "Congratulations! You won auction",
					Type:    notification.TypeWinner,
				})
			}
		}

		// Broadcast AUCTION_ENDED via WebSocket
		s.hub.BroadcastToRoom(auc.ID, &ws.Message{
			Type: "AUCTION_ENDED",
			Payload: map[string]interface{}{
				"auction_id": auc.ID,
				"winner_id":  auc.WinnerID,
			},
		})

		logger.Log.Infof("Auction %s ended (ACTIVE → ENDED)", auc.ID)
	}

	return nil
}
