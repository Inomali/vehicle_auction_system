package plate

import (
	"context"

	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/pkg/logger"
)

type Service interface {
	Create(ctx context.Context, userID string, req *CreatePlateRequest) (*PlateResponse, error)
	GetByID(ctx context.Context, id string) (*PlateResponse, error)
	Update(ctx context.Context, id string, req *UpdatePlateRequest) (*PlateResponse, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, req *PlateListRequest) ([]PlateResponse, int64, error)
	GetRegions(ctx context.Context) ([]RegionResponse, error)
	AddImages(ctx context.Context, plateID string, imageURLs []string) (*PlateResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, userID string, req *CreatePlateRequest) (*PlateResponse, error) {
	plate := &Plate{
		RegionID:    req.RegionID,
		PlateNumber: req.PlateNumber,
		Description: req.Description,
		CreatedBy:   userID,
	}

	if err := s.repo.Create(ctx, plate); err != nil {
		logger.Log.Errorf("Failed to create plate: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	// Add images
	for _, imgURL := range req.Images {
		img := &PlateImage{
			PlateID:  plate.ID,
			ImageURL: imgURL,
		}
		if err := s.repo.AddImage(ctx, img); err != nil {
			logger.Log.Errorf("Failed to add plate image: %v", err)
		}
	}

	return s.buildPlateResponse(ctx, plate)
}

func (s *service) GetByID(ctx context.Context, id string) (*PlateResponse, error) {
	plate, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get plate: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if plate == nil {
		return nil, appErrors.NotFound("Plate not found")
	}

	return s.buildPlateResponse(ctx, plate)
}

func (s *service) Update(ctx context.Context, id string, req *UpdatePlateRequest) (*PlateResponse, error) {
	plate, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get plate: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if plate == nil {
		return nil, appErrors.NotFound("Plate not found")
	}

	if req.RegionID > 0 {
		plate.RegionID = req.RegionID
	}
	if req.PlateNumber != "" {
		plate.PlateNumber = req.PlateNumber
	}
	if req.Description != "" {
		plate.Description = req.Description
	}
	if req.Status != "" {
		plate.Status = req.Status
	}

	if err := s.repo.Update(ctx, plate); err != nil {
		logger.Log.Errorf("Failed to update plate: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	return s.buildPlateResponse(ctx, plate)
}

func (s *service) Delete(ctx context.Context, id string) error {
	plate, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Log.Errorf("Failed to get plate: %v", err)
		return appErrors.ErrInternalServer
	}
	if plate == nil {
		return appErrors.NotFound("Plate not found")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		logger.Log.Errorf("Failed to delete plate: %v", err)
		return appErrors.ErrInternalServer
	}
	return nil
}

func (s *service) List(ctx context.Context, req *PlateListRequest) ([]PlateResponse, int64, error) {
	plates, total, err := s.repo.List(ctx, req)
	if err != nil {
		logger.Log.Errorf("Failed to list plates: %v", err)
		return nil, 0, appErrors.ErrInternalServer
	}

	var responses []PlateResponse
	for _, p := range plates {
		resp, err := s.buildPlateResponse(ctx, &p)
		if err != nil {
			continue
		}
		responses = append(responses, *resp)
	}

	return responses, total, nil
}

func (s *service) GetRegions(ctx context.Context) ([]RegionResponse, error) {
	regions, err := s.repo.GetAllRegions(ctx)
	if err != nil {
		logger.Log.Errorf("Failed to get regions: %v", err)
		return nil, appErrors.ErrInternalServer
	}

	var responses []RegionResponse
	for _, r := range regions {
		responses = append(responses, RegionResponse{
			ID:   r.ID,
			Name: r.Name,
			Code: r.Code,
		})
	}
	return responses, nil
}

func (s *service) AddImages(ctx context.Context, plateID string, imageURLs []string) (*PlateResponse, error) {
	plate, err := s.repo.GetByID(ctx, plateID)
	if err != nil {
		logger.Log.Errorf("Failed to get plate: %v", err)
		return nil, appErrors.ErrInternalServer
	}
	if plate == nil {
		return nil, appErrors.NotFound("Plate not found")
	}

	for _, imgURL := range imageURLs {
		img := &PlateImage{
			PlateID:  plateID,
			ImageURL: imgURL,
		}
		if err := s.repo.AddImage(ctx, img); err != nil {
			logger.Log.Errorf("Failed to add plate image: %v", err)
			return nil, appErrors.ErrInternalServer
		}
	}

	return s.buildPlateResponse(ctx, plate)
}

func (s *service) buildPlateResponse(ctx context.Context, plate *Plate) (*PlateResponse, error) {
	images, _ := s.repo.GetImages(ctx, plate.ID)
	region, _ := s.repo.GetRegionByID(ctx, plate.RegionID)

	var imgResponses []ImageResponse
	for _, img := range images {
		imgResponses = append(imgResponses, ImageResponse{
			ID:       img.ID,
			ImageURL: img.ImageURL,
		})
	}

	var regionResp *RegionResponse
	if region != nil {
		regionResp = &RegionResponse{
			ID:   region.ID,
			Name: region.Name,
			Code: region.Code,
		}
	}

	return &PlateResponse{
		ID:          plate.ID,
		RegionID:    plate.RegionID,
		Region:      regionResp,
		PlateNumber: plate.PlateNumber,
		Description: plate.Description,
		Status:      plate.Status,
		Images:      imgResponses,
		CreatedAt:   plate.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}
