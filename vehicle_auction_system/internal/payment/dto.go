package payment

import "time"

type CreatePaymentRequest struct {
	AuctionID string `json:"auction_id" validate:"required"`
	Provider  string `json:"provider" validate:"required,oneof=PAYME CLICK UZUM"`
}

type PaymentResponse struct {
	ID                string  `json:"id"`
	AuctionID         string  `json:"auction_id"`
	UserID            string  `json:"user_id"`
	Amount            float64 `json:"amount"`
	Provider          string  `json:"provider"`
	ProviderPaymentID string  `json:"provider_payment_id,omitempty"`
	Status            string  `json:"status"`
	PaidAt            *string `json:"paid_at,omitempty"`
	CreatedAt         string  `json:"created_at"`
}

type PaymentListRequest struct {
	Page    int    `form:"page" json:"page"`
	PerPage int    `form:"per_page" json:"per_page"`
	Status  string `form:"status" json:"status"`
}

// Payme callback request
type PaymeCallbackRequest struct {
	Method string      `json:"method"`
	Params interface{} `json:"params"`
	ID     int         `json:"id"`
}

// Click callback request
type ClickCallbackRequest struct {
	ClickTransID  int64  `json:"click_trans_id"`
	ServiceID     int    `json:"service_id"`
	MerchantID    string `json:"merchant_trans_id"`
	Amount        float64 `json:"amount"`
	Action        int    `json:"action"`
	SignString    string `json:"sign_string"`
	SignTime      string `json:"sign_time"`
}

// Callback response
type CallbackResponse struct {
	Result map[string]interface{} `json:"result,omitempty"`
	Error  map[string]interface{} `json:"error,omitempty"`
}

func ToPaymentResponse(p *Payment) *PaymentResponse {
	resp := &PaymentResponse{
		ID:                p.ID,
		AuctionID:         p.AuctionID,
		UserID:            p.UserID,
		Amount:            p.Amount,
		Provider:          p.Provider,
		ProviderPaymentID: p.ProviderPaymentID,
		Status:            p.Status,
		CreatedAt:         p.CreatedAt.Format(time.RFC3339),
	}
	if p.PaidAt != nil {
		paidAt := p.PaidAt.Format(time.RFC3339)
		resp.PaidAt = &paidAt
	}
	return resp
}
