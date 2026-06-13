package plate

type CreatePlateRequest struct {
	RegionID    int      `json:"region_id" validate:"required"`
	PlateNumber string   `json:"plate_number" validate:"required,min=2,max=20"`
	Description string   `json:"description" validate:"max=500"`
	Images      []string `json:"images"`
}

type UpdatePlateRequest struct {
	RegionID    int    `json:"region_id"`
	PlateNumber string `json:"plate_number" validate:"max=20"`
	Description string `json:"description" validate:"max=500"`
	Status      string `json:"status"`
}

type PlateListRequest struct {
	Page     int    `form:"page" json:"page"`
	PerPage  int    `form:"per_page" json:"per_page"`
	RegionID int    `form:"region_id" json:"region_id"`
	Status   string `form:"status" json:"status"`
	Search   string `form:"search" json:"search"`
}

type PlateResponse struct {
	ID          string         `json:"id"`
	RegionID    int            `json:"region_id"`
	Region      *RegionResponse `json:"region,omitempty"`
	PlateNumber string         `json:"plate_number"`
	Description string         `json:"description"`
	Status      string         `json:"status"`
	Images      []ImageResponse `json:"images,omitempty"`
	CreatedAt   string         `json:"created_at"`
}

type RegionResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type ImageResponse struct {
	ID       string `json:"id"`
	ImageURL string `json:"image_url"`
}
