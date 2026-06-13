package user

type SubmitDocumentRequest struct {
	PassportSeries string `json:"passport_series" validate:"required,min=2,max=20"`
	PassportNumber string `json:"passport_number" validate:"required,min=5,max=20"`
	PINFL          string `json:"pinfl" validate:"required,pinfl"`
	FrontImage     string `json:"front_image" validate:"required"`
	BackImage      string `json:"back_image" validate:"required"`
}

type UpdateProfileRequest struct {
	FullName string `json:"full_name" validate:"min=2,max=255"`
	Phone    string `json:"phone" validate:"uz_phone"`
}

type DocumentResponse struct {
	ID             string `json:"id"`
	PassportSeries string `json:"passport_series"`
	PassportNumber string `json:"passport_number"`
	PINFL          string `json:"pinfl"`
	FrontImage     string `json:"front_image"`
	BackImage      string `json:"back_image"`
	Status         string `json:"status"`
}

type UserProfileResponse struct {
	ID            string `json:"id"`
	FullName      string `json:"full_name"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	Role          string `json:"role"`
	Status        string `json:"status"`
	EmailVerified bool   `json:"email_verified"`
	PhoneVerified bool   `json:"phone_verified"`
	CreatedAt     string `json:"created_at"`
}

type UserListRequest struct {
	Page    int    `form:"page" json:"page"`
	PerPage int    `form:"per_page" json:"per_page"`
	Search  string `form:"search" json:"search"`
	Status  string `form:"status" json:"status"`
	Role    string `form:"role" json:"role"`
}

type AddFavoriteRequest struct {
	AuctionID string `json:"auction_id" validate:"required"`
}
