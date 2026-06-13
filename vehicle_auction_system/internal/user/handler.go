package user

import (
	"github.com/gin-gonic/gin"
	appErrors "vehicle_auction_system/internal/shared/errors"
	"vehicle_auction_system/internal/shared/middleware"
	"vehicle_auction_system/internal/shared/response"
	"vehicle_auction_system/internal/shared/validator"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// GetProfile godoc
// @Summary Get user profile
// @Description Get the authenticated user's detailed profile
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=UserProfileResponse} "User profile"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "User not found"
// @Router /users/me [get]
func (h *Handler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)

	result, err := h.service.GetProfile(c.Request.Context(), userID)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, result)
}

// UpdateProfile godoc
// @Summary Update user profile
// @Description Update the authenticated user's profile information
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateProfileRequest true "Profile update data"
// @Success 200 {object} response.Response{data=UserProfileResponse} "Profile updated"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 422 {object} response.Response "Validation Error"
// @Router /users/me [put]
func (h *Handler) UpdateProfile(c *gin.Context) {
	var req UpdateProfileRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.service.UpdateProfile(c.Request.Context(), userID, &req)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, result)
}

// SubmitDocument godoc
// @Summary Submit verification documents
// @Description Upload passport and identification documents for user verification
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SubmitDocumentRequest true "Document submission data"
// @Success 201 {object} response.Response{data=DocumentResponse} "Document submitted"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 422 {object} response.Response "Validation Error"
// @Router /users/documents [post]
func (h *Handler) SubmitDocument(c *gin.Context) {
	var req SubmitDocumentRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.service.SubmitDocument(c.Request.Context(), userID, &req)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.Created(c, result)
}

// GetDocument godoc
// @Summary Get user documents
// @Description Get the authenticated user's submitted verification documents
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=DocumentResponse} "User documents"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Documents not found"
// @Router /users/documents [get]
func (h *Handler) GetDocument(c *gin.Context) {
	userID := middleware.GetUserID(c)

	result, err := h.service.GetDocument(c.Request.Context(), userID)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, result)
}

// AddFavorite godoc
// @Summary Add auction to favorites
// @Description Add an auction to the authenticated user's favorites list
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body AddFavoriteRequest true "Auction ID to favorite"
// @Success 200 {object} response.Response "Added to favorites"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 409 {object} response.Response "Already in favorites"
// @Router /favorites [post]
func (h *Handler) AddFavorite(c *gin.Context) {
	var req AddFavoriteRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		// Fallback: check URL param
		auctionID := c.Param("auction_id")
		if auctionID == "" {
			response.ValidationError(c, err.Error())
			return
		}
		req.AuctionID = auctionID
	}

	userID := middleware.GetUserID(c)

	if err := h.service.AddFavorite(c.Request.Context(), userID, req.AuctionID); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Added to favorites", nil)
}

// RemoveFavorite godoc
// @Summary Remove auction from favorites
// @Description Remove an auction from the authenticated user's favorites list
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param auction_id path string true "Auction ID"
// @Success 200 {object} response.Response "Removed from favorites"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Favorite not found"
// @Router /favorites/{auction_id} [delete]
func (h *Handler) RemoveFavorite(c *gin.Context) {
	auctionID := c.Param("auction_id")
	userID := middleware.GetUserID(c)

	if err := h.service.RemoveFavorite(c.Request.Context(), userID, auctionID); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Removed from favorites", nil)
}

// GetFavorites godoc
// @Summary Get user favorites
// @Description Get all auctions in the authenticated user's favorites list
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response "User favorites list"
// @Failure 401 {object} response.Response "Unauthorized"
// @Router /favorites [get]
func (h *Handler) GetFavorites(c *gin.Context) {
	userID := middleware.GetUserID(c)

	result, err := h.service.GetFavorites(c.Request.Context(), userID)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, result)
}

// ApplySeller godoc
// @Summary Apply to become a seller
// @Description Submit an application to become a seller on the platform
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response "Seller application submitted"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 409 {object} response.Response "Already applied"
// @Router /users/apply-seller [post]
func (h *Handler) ApplySeller(c *gin.Context) {
	userID := middleware.GetUserID(c)

	if err := h.service.ApplySeller(c.Request.Context(), userID); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.SuccessWithMessage(c, "Seller application submitted", nil)
}
