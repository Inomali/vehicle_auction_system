package user

import (
	"context"

	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/pkg/logger"
)

type Service interface {
	GetProfile(ctx context.Context, userID string) (*UserProfileResponse, error)
	UpdateProfile(ctx context.Context, userID string, req *UpdateProfileRequest) (*UserProfileResponse, error)
	SubmitDocument(ctx context.Context, userID string, req *SubmitDocumentRequest) (*DocumentResponse, error)
	GetDocument(ctx context.Context, userID string) (*DocumentResponse, error)
	AddFavorite(ctx context.Context, userID, auctionID string) error
	RemoveFavorite(ctx context.Context, userID, auctionID string) error
	GetFavorites(ctx context.Context, userID string) ([]FavoriteAuction, error)
	ApplySeller(ctx context.Context, userID string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetProfile(ctx context.Context, userID string) (*UserProfileResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get user profile: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if user == nil {
		return nil, appErrors.ErrUserNotFound
	}

	return &UserProfileResponse{
		ID:            user.ID,
		FullName:      user.FullName,
		Email:         user.Email,
		Phone:         user.Phone,
		Role:          user.Role,
		Status:        user.Status,
		EmailVerified: user.EmailVerified,
		PhoneVerified: user.PhoneVerified,
		CreatedAt:     user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *service) UpdateProfile(ctx context.Context, userID string, req *UpdateProfileRequest) (*UserProfileResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get user: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if user == nil {
		return nil, appErrors.ErrUserNotFound
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}

	if err := s.repo.UpdateUser(ctx, user); err != nil {
		logger.Log.Errorf("Failed to update user: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	return &UserProfileResponse{
		ID:            user.ID,
		FullName:      user.FullName,
		Email:         user.Email,
		Phone:         user.Phone,
		Role:          user.Role,
		Status:        user.Status,
		EmailVerified: user.EmailVerified,
		PhoneVerified: user.PhoneVerified,
		CreatedAt:     user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *service) SubmitDocument(ctx context.Context, userID string, req *SubmitDocumentRequest) (*DocumentResponse, error) {
	// Check if user already has a pending or approved document
	existing, err := s.repo.GetDocumentByUserID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get document: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if existing != nil && (existing.Status == DocStatusPending || existing.Status == DocStatusApproved) {
		return nil, appErrors.BadRequest("You already have a document submission")
	}

	doc := &UserDocument{
		UserID:         userID,
		PassportSeries: req.PassportSeries,
		PassportNumber: req.PassportNumber,
		PINFL:          req.PINFL,
		FrontImage:     req.FrontImage,
		BackImage:      req.BackImage,
	}

	if err := s.repo.SubmitDocument(ctx, doc); err != nil {
		logger.Log.Errorf("Failed to submit document: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	return &DocumentResponse{
		ID:             doc.ID,
		PassportSeries: doc.PassportSeries,
		PassportNumber: doc.PassportNumber,
		PINFL:          doc.PINFL,
		FrontImage:     doc.FrontImage,
		BackImage:      doc.BackImage,
		Status:         doc.Status,
	}, nil
}

func (s *service) GetDocument(ctx context.Context, userID string) (*DocumentResponse, error) {
	doc, err := s.repo.GetDocumentByUserID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get document: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if doc == nil {
		return nil, appErrors.NotFound("No document found")
	}

	return &DocumentResponse{
		ID:             doc.ID,
		PassportSeries: doc.PassportSeries,
		PassportNumber: doc.PassportNumber,
		PINFL:          doc.PINFL,
		FrontImage:     doc.FrontImage,
		BackImage:      doc.BackImage,
		Status:         doc.Status,
	}, nil
}

func (s *service) AddFavorite(ctx context.Context, userID, auctionID string) error {
	if err := s.repo.AddFavorite(ctx, userID, auctionID); err != nil {
		logger.Log.Errorf("Failed to add favorite: %v", err)
		return appErrors.ErrInternalServer
	}
	return nil
}

func (s *service) RemoveFavorite(ctx context.Context, userID, auctionID string) error {
	if err := s.repo.RemoveFavorite(ctx, userID, auctionID); err != nil {
		logger.Log.Errorf("Failed to remove favorite: %v", err)
		return appErrors.ErrInternalServer
	}
	return nil
}

func (s *service) GetFavorites(ctx context.Context, userID string) ([]FavoriteAuction, error) {
	favorites, err := s.repo.GetFavorites(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get favorites: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	return favorites, nil
}

func (s *service) ApplySeller(ctx context.Context, userID string) error {
	// Check user is a buyer
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to get user: %v", err)
		return appErrors.ErrInternalServer
	}
	if user == nil {
		return appErrors.ErrUserNotFound
	}
	if user.Role != "buyer" {
		return appErrors.BadRequest("Only buyers can apply to become sellers")
	}

	// Check if already has pending application
	hasPending, err := s.repo.HasPendingSellerApplication(ctx, userID)
	if err != nil {
		logger.Log.Errorf("Failed to check seller application: %v", err)
		return appErrors.ErrInternalServer
	}
	if hasPending {
		return appErrors.BadRequest("You already have a pending seller application")
	}

	// Create application
	if err := s.repo.CreateSellerApplication(ctx, userID); err != nil {
		logger.Log.Errorf("Failed to create seller application: %v", err)
		return appErrors.ErrInternalServer
	}

	return nil
}
