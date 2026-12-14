package purchaseprocessing

import (
	"context"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"fmt"
	"time"
)

type FamilyMemberRepository interface {
	GetByUser(context.Context, entity.UserID) (entity.FamilyMember, error)
}
type TransactionRepository interface {
	GetByID(context.Context, entity.WalletTransactionID) (entity.WalletTransaction, error)
	MarkProcessing(context.Context, entity.WalletTransactionID, entity.FamilyMemberID, time.Time) (entity.WalletTransaction, error)
}
type TimeProvider interface{ Now() time.Time }
type UseCase struct {
	members      FamilyMemberRepository
	transactions TransactionRepository
	clock        TimeProvider
}

func New(m FamilyMemberRepository, t TransactionRepository, c TimeProvider) *UseCase {
	return &UseCase{m, t, c}
}
func (u *UseCase) Process(ctx context.Context, req entity.PurchaseActionRequest) (entity.WalletTransaction, error) {
	member, err := u.members.GetByUser(ctx, req.UserID)
	if err != nil {
		return entity.WalletTransaction{}, fmt.Errorf("can't get family member: %w", err)
	}
	if member.Role != entity.FamilyRoleParent {
		return entity.WalletTransaction{}, domain.ForbiddenError()
	}
	purchase, err := u.transactions.GetByID(ctx, req.TransactionID)
	if err != nil {
		return entity.WalletTransaction{}, fmt.Errorf("can't get purchase: %w", err)
	}
	if purchase.FamilyID != member.FamilyID || purchase.Type != entity.WalletTransactionTypePurchase {
		return entity.WalletTransaction{}, domain.NotFound("purchase not found")
	}
	result, err := u.transactions.MarkProcessing(ctx, purchase.ID, member.ID, u.clock.Now())
	if err != nil {
		return entity.WalletTransaction{}, fmt.Errorf("can't process purchase: %w", err)
	}
	return result, nil
}
