package wallettransaction

import (
	"familyquest-backend/internal/domain/entity"
	"github.com/google/uuid"
	"time"
)

type transaction struct {
	ID                 uuid.UUID  `db:"id"`
	MemberID           uuid.UUID  `db:"member_id"`
	FamilyID           uuid.UUID  `db:"family_id"`
	Type               string     `db:"type"`
	Status             string     `db:"status"`
	Amount             int64      `db:"amount"`
	SeasonID           *uuid.UUID `db:"season_id"`
	ProductID          *uuid.UUID `db:"product_id"`
	ProductTitle       *string    `db:"product_title"`
	ProductDescription *string    `db:"product_description"`
	ProductCategory    *string    `db:"product_category"`
	ProductPrice       *int64     `db:"product_price"`
	ProcessedBy        *uuid.UUID `db:"processed_by"`
	ProcessingAt       *time.Time `db:"processing_at"`
	CompletedAt        *time.Time `db:"completed_at"`
	CancelledAt        *time.Time `db:"cancelled_at"`
	CreatedAt          time.Time  `db:"created_at"`
}

func (t transaction) toEntity() entity.WalletTransaction {
	result := entity.WalletTransaction{ID: entity.WalletTransactionID(t.ID), MemberID: entity.FamilyMemberID(t.MemberID), FamilyID: entity.FamilyID(t.FamilyID), Type: entity.WalletTransactionType(t.Type), Status: entity.WalletTransactionStatus(t.Status), Amount: t.Amount, ProcessingAt: t.ProcessingAt, CompletedAt: t.CompletedAt, CancelledAt: t.CancelledAt, CreatedAt: t.CreatedAt}
	if t.SeasonID != nil {
		id := entity.SeasonID(*t.SeasonID)
		result.SeasonID = &id
	}
	if t.ProductID != nil {
		id := entity.ShopProductID(*t.ProductID)
		result.ProductID = &id
	}
	if t.ProductTitle != nil {
		result.ProductTitle = *t.ProductTitle
	}
	if t.ProductDescription != nil {
		result.ProductDescription = *t.ProductDescription
	}
	if t.ProductCategory != nil {
		result.ProductCategory = *t.ProductCategory
	}
	if t.ProductPrice != nil {
		result.ProductPrice = *t.ProductPrice
	}
	if t.ProcessedBy != nil {
		id := entity.FamilyMemberID(*t.ProcessedBy)
		result.ProcessedBy = &id
	}
	return result
}

type transactionList []transaction

func (l transactionList) toEntities() []entity.WalletTransaction {
	result := make([]entity.WalletTransaction, len(l))
	for i, t := range l {
		result[i] = t.toEntity()
	}
	return result
}
