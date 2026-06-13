package errors

import "net/http"

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(code int, message, detail string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Detail:  detail,
	}
}

// Common errors
var (
	ErrBadRequest          = NewAppError(http.StatusBadRequest, "Bad request", "")
	ErrUnauthorized        = NewAppError(http.StatusUnauthorized, "Unauthorized", "")
	ErrForbidden           = NewAppError(http.StatusForbidden, "Forbidden", "")
	ErrNotFound            = NewAppError(http.StatusNotFound, "Not found", "")
	ErrConflict            = NewAppError(http.StatusConflict, "Conflict", "")
	ErrInternalServer      = NewAppError(http.StatusInternalServerError, "Internal server error", "")
	ErrValidation          = NewAppError(http.StatusUnprocessableEntity, "Validation error", "")
	ErrTooManyRequests     = NewAppError(http.StatusTooManyRequests, "Too many requests", "")
	ErrInvalidCredentials  = NewAppError(http.StatusUnauthorized, "Invalid credentials", "")
	ErrEmailAlreadyExists  = NewAppError(http.StatusConflict, "Email already exists", "")
	ErrPhoneAlreadyExists  = NewAppError(http.StatusConflict, "Phone already exists", "")
	ErrUserNotFound        = NewAppError(http.StatusNotFound, "User not found", "")
	ErrAuctionNotFound     = NewAppError(http.StatusNotFound, "Auction not found", "")
	ErrAuctionNotActive    = NewAppError(http.StatusBadRequest, "Auction is not active", "")
	ErrBidTooLow           = NewAppError(http.StatusBadRequest, "Bid amount is too low", "")
	ErrInsufficientDeposit = NewAppError(http.StatusPaymentRequired, "Insufficient deposit", "")
	ErrAuctionEnded        = NewAppError(http.StatusBadRequest, "Auction has ended", "")
	ErrSelfBid             = NewAppError(http.StatusBadRequest, "Cannot bid on your own auction", "")
	ErrTokenExpired        = NewAppError(http.StatusUnauthorized, "Token has expired", "")
	ErrTokenInvalid        = NewAppError(http.StatusUnauthorized, "Token is invalid", "")
	ErrPriceChanged        = NewAppError(http.StatusConflict, "Price has changed, please retry with updated amount", "")
)

func BadRequest(detail string) *AppError {
	return NewAppError(http.StatusBadRequest, "Bad request", detail)
}

func NotFound(detail string) *AppError {
	return NewAppError(http.StatusNotFound, "Not found", detail)
}

func Validation(detail string) *AppError {
	return NewAppError(http.StatusUnprocessableEntity, "Validation error", detail)
}

func Internal(detail string) *AppError {
	return NewAppError(http.StatusInternalServerError, "Internal server error", detail)
}

func Forbidden(detail string) *AppError {
	return NewAppError(http.StatusForbidden, "Forbidden", detail)
}
