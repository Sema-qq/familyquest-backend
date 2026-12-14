package wallet

import "time"

type walletResponse struct {
	ID               string `json:"id"`
	Balance          int64  `json:"balance"`
	ReservedBalance  int64  `json:"reserved_balance"`
	AvailableBalance int64  `json:"available_balance"`
}
type transactionResponse struct {
	ID           string                   `json:"id"`
	Type         string                   `json:"type"`
	Status       string                   `json:"status"`
	Amount       int64                    `json:"amount"`
	SeasonID     *string                  `json:"season_id,omitempty"`
	Product      *productSnapshotResponse `json:"product,omitempty"`
	ProcessingAt *time.Time               `json:"processing_at,omitempty"`
	CompletedAt  *time.Time               `json:"completed_at,omitempty"`
	CancelledAt  *time.Time               `json:"cancelled_at,omitempty"`
	CreatedAt    time.Time                `json:"created_at"`
}
type productSnapshotResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Price       int64  `json:"price"`
}
type transactionsResponse struct {
	Items []transactionResponse `json:"items"`
}
