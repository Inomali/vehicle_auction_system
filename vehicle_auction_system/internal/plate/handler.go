package plate

import (
	"fmt"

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

// Create godoc
// @Summary Create a new plate
// @Description Create a new license plate listing (seller/admin only)
// @Tags plates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreatePlateRequest true "Plate creation data"
// @Success 201 {object} response.Response{data=PlateResponse} "Plate created successfully"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 422 {object} response.Response "Validation Error"
// @Router /plates [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreatePlateRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	result, err := h.service.Create(c.Request.Context(), userID, &req)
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

// GetByID godoc
// @Summary Get plate by ID
// @Description Get detailed information about a specific plate
// @Tags plates
// @Accept json
// @Produce json
// @Param id path string true "Plate ID"
// @Success 200 {object} response.Response{data=PlateResponse} "Plate details"
// @Failure 404 {object} response.Response "Plate not found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /plates/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")

	result, err := h.service.GetByID(c.Request.Context(), id)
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

// Update godoc
// @Summary Update a plate
// @Description Update an existing plate's information
// @Tags plates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Plate ID"
// @Param request body UpdatePlateRequest true "Plate update data"
// @Success 200 {object} response.Response{data=PlateResponse} "Plate updated successfully"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Plate not found"
// @Failure 422 {object} response.Response "Validation Error"
// @Router /plates/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")

	var req UpdatePlateRequest
	if err := validator.ValidateRequest(c, &req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	result, err := h.service.Update(c.Request.Context(), id, &req)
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

// Delete godoc
// @Summary Delete a plate
// @Description Delete an existing plate listing
// @Tags plates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Plate ID"
// @Success 204 "Plate deleted successfully"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Plate not found"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /plates/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.NoContent(c)
}

// List godoc
// @Summary List plates
// @Description Get a paginated list of plates with optional filters
// @Tags plates
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Param region_id query int false "Filter by region ID"
// @Param status query string false "Filter by status"
// @Param search query string false "Search by plate number"
// @Success 200 {object} response.Response{data=[]PlateResponse,meta=response.Meta} "List of plates"
// @Failure 422 {object} response.Response "Validation Error"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /plates [get]
func (h *Handler) List(c *gin.Context) {
	var req PlateListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	plates, total, err := h.service.List(c.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	perPage := req.PerPage
	if perPage < 1 {
		perPage = 20
	}
	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response.SuccessWithMeta(c, plates, &response.Meta{
		Page:       req.Page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// GetRegions godoc
// @Summary Get all regions
// @Description Get list of all available regions
// @Tags plates
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]RegionResponse} "List of regions"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /regions [get]
func (h *Handler) GetRegions(c *gin.Context) {
	regions, err := h.service.GetRegions(c.Request.Context())
	if err != nil {
		if appErr, ok := err.(*appErrors.AppError); ok {
			response.Error(c, appErr)
			return
		}
		response.InternalError(c)
		return
	}

	response.Success(c, regions)
}

// UploadImages godoc
// @Summary Upload plate images
// @Description Upload one or more images for a plate
// @Tags plates
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path string true "Plate ID"
// @Param images formData file true "Image files"
// @Success 200 {object} response.Response{data=PlateResponse} "Images uploaded successfully"
// @Failure 400 {object} response.Response "Bad Request"
// @Failure 401 {object} response.Response "Unauthorized"
// @Failure 404 {object} response.Response "Plate not found"
// @Failure 422 {object} response.Response "Validation Error"
// @Failure 500 {object} response.Response "Internal Server Error"
// @Router /plates/{id}/images [post]
func (h *Handler) UploadImages(c *gin.Context) {
	id := c.Param("id")

	form, err := c.MultipartForm()
	if err != nil {
		response.ValidationError(c, "Invalid multipart form")
		return
	}

	files := form.File["images"]
	if len(files) == 0 {
		response.ValidationError(c, "No images provided")
		return
	}

	var imageURLs []string
	for _, file := range files {
		// Save file to uploads directory
		filename := fmt.Sprintf("%s_%s", id, file.Filename)
		dst := fmt.Sprintf("./uploads/plates/%s", filename)

		if err := c.SaveUploadedFile(file, dst); err != nil {
			response.InternalError(c)
			return
		}

		imageURLs = append(imageURLs, fmt.Sprintf("/uploads/plates/%s", filename))
	}

	// Add images to plate
	result, err := h.service.AddImages(c.Request.Context(), id, imageURLs)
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
