package plate

import "time"

type Region struct {
	ID   int    `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	Code string `json:"code" db:"code"`
}

type Plate struct {
	ID          string    `json:"id" db:"id"`
	RegionID    int       `json:"region_id" db:"region_id"`
	PlateNumber string    `json:"plate_number" db:"plate_number"`
	Description string    `json:"description" db:"description"`
	Status      string    `json:"status" db:"status"`
	CreatedBy   string    `json:"created_by" db:"created_by"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type PlateImage struct {
	ID        string    `json:"id" db:"id"`
	PlateID   string    `json:"plate_id" db:"plate_id"`
	ImageURL  string    `json:"image_url" db:"image_url"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Plate statuses
const (
	PlateStatusAvailable = "AVAILABLE"
	PlateStatusAuction   = "AUCTION"
	PlateStatusSold      = "SOLD"
	PlateStatusArchived  = "ARCHIVED"
)
