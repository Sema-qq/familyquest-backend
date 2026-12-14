package entity

import (
	"time"

	"github.com/google/uuid"
)

type Wallet struct {
	ID              FamilyMemberID
	MemberID        FamilyMemberID
	Balance         int64
	ReservedBalance int64
}

func (w Wallet) AvailableBalance() int64 { return w.Balance - w.ReservedBalance }

type WalletTransactionID uuid.UUID

func (id WalletTransactionID) String() string  { return id.UUID().String() }
func (id WalletTransactionID) UUID() uuid.UUID { return uuid.UUID(id) }

type WalletTransactionType string

const (
	WalletTransactionTypeSeasonCredit WalletTransactionType = "season_credit"
	WalletTransactionTypePurchase     WalletTransactionType = "purchase"
)

type WalletTransactionStatus string

const (
	WalletTransactionStatusPending    WalletTransactionStatus = "pending"
	WalletTransactionStatusProcessing WalletTransactionStatus = "processing"
	WalletTransactionStatusCompleted  WalletTransactionStatus = "completed"
	WalletTransactionStatusCancelled  WalletTransactionStatus = "cancelled"
)

type WalletTransaction struct {
	ID                 WalletTransactionID
	MemberID           FamilyMemberID
	FamilyID           FamilyID
	Type               WalletTransactionType
	Status             WalletTransactionStatus
	Amount             int64
	SeasonID           *SeasonID
	ProductID          *ShopProductID
	ProductTitle       string
	ProductDescription string
	ProductCategory    string
	ProductPrice       int64
	ProcessedBy        *FamilyMemberID
	ProcessingAt       *time.Time
	CompletedAt        *time.Time
	CancelledAt        *time.Time
	CreatedAt          time.Time
}

type SeasonCreditCreate struct {
	ID       WalletTransactionID
	MemberID FamilyMemberID
	SeasonID SeasonID
	Amount   int64
	At       time.Time
}

type PurchaseCreate struct {
	ID        WalletTransactionID
	MemberID  FamilyMemberID
	Product   ShopProduct
	CreatedAt time.Time
}

type PurchaseRequest struct {
	UserID    UserID
	ProductID ShopProductID
}

type PurchaseActionRequest struct {
	UserID        UserID
	TransactionID WalletTransactionID
}
