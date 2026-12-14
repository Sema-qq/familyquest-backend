package shop

import "time"

type createProductRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Price       int64  `json:"price"`
}
type productResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Price       int64  `json:"price"`
	Active      bool   `json:"active"`
}
type productsResponse struct {
	Items []productResponse `json:"items"`
}
type productSnapshotResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Price       int64  `json:"price"`
}
type purchaseResponse struct {
	ID           string                  `json:"id"`
	MemberID     string                  `json:"member_id"`
	Status       string                  `json:"status"`
	Amount       int64                   `json:"amount"`
	Product      productSnapshotResponse `json:"product"`
	ProcessedBy  *string                 `json:"processed_by,omitempty"`
	ProcessingAt *time.Time              `json:"processing_at,omitempty"`
	CompletedAt  *time.Time              `json:"completed_at,omitempty"`
	CancelledAt  *time.Time              `json:"cancelled_at,omitempty"`
	CreatedAt    time.Time               `json:"created_at"`
}
type purchasesResponse struct {
	Items []purchaseResponse `json:"items"`
}
