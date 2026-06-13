package payment

import (
	"context"
	"fmt"
	"time"

	"vehicle_auction_system/internal/auction"
	"vehicle_auction_system/internal/notification"
	"vehicle_auction_system/internal/plate"
	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/pkg/logger"
)

type Service interface {
	CreatePayment(ctx context.Context, userID string, req *CreatePaymentRequest) (*PaymentResponse, error)
	GetPayment(ctx context.Context, id string) (*PaymentResponse, error)
	ListPayments(ctx context.Context, userID string, req *PaymentListRequest) ([]PaymentResponse, int64, error)
	ConfirmPayment(ctx context.Context, paymentID, providerPaymentID string) error
	HandlePaymeCallback(ctx context.Context, req *PaymeCallbackRequest) (*CallbackResponse, error)
	HandleClickCallback(ctx context.Context, req *ClickCallbackRequest) (*CallbackResponse, error)
}

type service struct {
	repo        Repository
	auctionRepo auction.Repository
	plateRepo   plate.Repository
	notifSvc    notification.Service
}

func NewService(repo Repository, auctionRepo auction.Repository, plateRepo plate.Repository, notifSvc notification.Service) Service {
	return &service{
		repo:        repo,
		auctionRepo: auctionRepo,
		plateRepo:   plateRepo,
		notifSvc:    notifSvc,
	}
}

func (s *service) CreatePayment(ctx context.Context, userID string, req *CreatePaymentRequest) (*PaymentResponse, error) {
	// Check if auction winner
	winner, err := s.auctionRepo.GetWinnerByAuctionID(ctx, req.AuctionID)
	if err != nil {
		logger.Log.Errorf("Failed to get winner: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if winner == nil || winner.UserID != userID {
		return nil, appErrors.Forbidden("You are not the winner of this auction")
	}

	if winner.Status != auction.WinnerStatusWaitingPayment {
		return nil, appErrors.BadRequest("Payment already processed or expired")
	}

	// Check if payment already exists
	existing, err := s.repo.GetByAuctionAndUser(ctx, req.AuctionID, userID)
	if err != nil {
		logger.Log.Errorf("Failed to check existing payment: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if existing != nil && existing.Status == PaymentStatusSuccess {
		return nil, appErrors.BadRequest("Payment already completed")
	}

	payment := &Payment{
		AuctionID: req.AuctionID,
		UserID:    userID,
		Amount:    winner.WinningAmount,
		Provider:  req.Provider,
	}

	if err := s.repo.Create(ctx, payment); err != nil {
		logger.Log.Errorf("Failed to create payment: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	return ToPaymentResponse(payment), nil
}

func (s *service) GetPayment(ctx context.Context, id string) (*PaymentResponse, error) {
	payment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get payment: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if payment == nil {
		return nil, appErrors.NotFound("Payment not found")
	}

	return ToPaymentResponse(payment), nil
}

func (s *service) ListPayments(ctx context.Context, userID string, req *PaymentListRequest) ([]PaymentResponse, int64, error) {
	payments, total, err := s.repo.List(ctx, userID, req)
	if err != nil {
		logger.Log.Errorf("Failed to list payments: %v", err)
		return nil, 0, appErrors.ErrInternalServer
	}

	var responses []PaymentResponse
	for _, p := range payments {
		responses = append(responses, *ToPaymentResponse(&p))
	}

	return responses, total, nil
}

func (s *service) ConfirmPayment(ctx context.Context, paymentID, providerPaymentID string) error {
	payment, err := s.repo.GetByID(ctx, paymentID)
	if err != nil {
		logger.Log.Errorf("Failed to get payment: %v", err)
		return appErrors.ErrInternalServer
	}
	if payment == nil {
		return appErrors.NotFound("Payment not found")
	}

	if err := s.repo.SetPaid(ctx, paymentID, providerPaymentID); err != nil {
		logger.Log.Errorf("Failed to confirm payment: %v", err)
		return appErrors.ErrInternalServer
	}

	// Update winner status to PAID
	if err := s.auctionRepo.UpdateWinnerStatus(ctx, payment.AuctionID, auction.WinnerStatusPaid); err != nil {
		logger.Log.Errorf("Failed to update winner status: %v", err)
	}

	// Transition auction from ENDED to PAID
	if err := s.auctionRepo.UpdateStatus(ctx, payment.AuctionID, auction.AuctionStatusPaid); err != nil {
		logger.Log.Errorf("Failed to update auction status to PAID: %v", err)
	}

	// Get auction to find plate_id
	auc, err := s.auctionRepo.GetByID(ctx, payment.AuctionID)
	if err == nil && auc != nil {
		// Update plate status to SOLD
		if err := s.plateRepo.UpdateStatus(ctx, auc.PlateID, plate.PlateStatusSold); err != nil {
			logger.Log.Errorf("Failed to update plate status to SOLD: %v", err)
		}
	}

	// Send payment confirmation notification
	_ = s.notifSvc.Create(ctx, &notification.CreateNotificationRequest{
		UserID:  payment.UserID,
		Title:   "To'lov qabul qilindi",
		Message: "Payment received",
		Type:    notification.TypePayment,
	})

	return nil
}

func (s *service) HandlePaymeCallback(ctx context.Context, req *PaymeCallbackRequest) (*CallbackResponse, error) {
	// Basic Payme callback handling
	// In production, verify merchant key and implement full Payme protocol
	logger.Log.Infof("Payme callback received: method=%s", req.Method)

	// Log transaction
	tx := &PaymentTransaction{
		RequestData: fmt.Sprintf("%+v", req),
	}

	switch req.Method {
	case "CheckPerformTransaction":
		return &CallbackResponse{
			Result: map[string]interface{}{
				"allow": true,
			},
		}, nil
	case "CreateTransaction":
		return &CallbackResponse{
			Result: map[string]interface{}{
				"create_time": time.Now().UnixMilli(),
				"transaction": "0",
				"state":       1,
			},
		}, nil
	case "PerformTransaction":
		// Extract payment ID from params and confirm
		return &CallbackResponse{
			Result: map[string]interface{}{
				"perform_time": time.Now().UnixMilli(),
				"transaction":  "0",
				"state":        2,
			},
		}, nil
	default:
		_ = tx
		return &CallbackResponse{
			Error: map[string]interface{}{
				"code":    -32601,
				"message": "Method not found",
			},
		}, nil
	}
}

func (s *service) HandleClickCallback(ctx context.Context, req *ClickCallbackRequest) (*CallbackResponse, error) {
	// Basic Click callback handling
	// In production, verify sign_string and implement full Click protocol
	logger.Log.Infof("Click callback received: action=%d, merchant_id=%s", req.Action, req.MerchantID)

	switch req.Action {
	case 0: // Prepare
		return &CallbackResponse{
			Result: map[string]interface{}{
				"click_trans_id":   req.ClickTransID,
				"merchant_trans_id": req.MerchantID,
				"error":            0,
				"error_note":       "Success",
			},
		}, nil
	case 1: // Complete
		// Confirm payment
		if req.MerchantID != "" {
			_ = s.ConfirmPayment(ctx, req.MerchantID, fmt.Sprintf("%d", req.ClickTransID))
		}
		return &CallbackResponse{
			Result: map[string]interface{}{
				"click_trans_id":    req.ClickTransID,
				"merchant_trans_id": req.MerchantID,
				"error":             0,
				"error_note":        "Success",
			},
		}, nil
	default:
		return &CallbackResponse{
			Error: map[string]interface{}{
				"error":      -1,
				"error_note": "Unknown action",
			},
		}, nil
	}
}
