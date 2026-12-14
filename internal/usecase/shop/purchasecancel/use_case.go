package purchasecancel

import (
	"context"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"fmt"
	"time"
)

type FamilyMemberRepository interface {
	GetByUser(context.Context, entity.UserID) (entity.FamilyMember, error)
	Release(context.Context, entity.FamilyMemberID, int64) error
}
type TransactionRepository interface {
	GetByID(context.Context, entity.WalletTransactionID) (entity.WalletTransaction, error)
	MarkCancelled(context.Context, entity.WalletTransactionID, entity.FamilyMemberID, time.Time) (entity.WalletTransaction, error)
}
type TxManager interface {
	WithinTx(context.Context, func(context.Context) error) error
}
type TimeProvider interface{ Now() time.Time }
type UseCase struct {
	members      FamilyMemberRepository
	transactions TransactionRepository
	tx           TxManager
	clock        TimeProvider
}

func New(m FamilyMemberRepository, t TransactionRepository, tx TxManager, c TimeProvider) *UseCase {
	return &UseCase{m, t, tx, c}
}
func (u *UseCase) Cancel(ctx context.Context, req entity.PurchaseActionRequest) (result entity.WalletTransaction, err error) {
	member, err := u.members.GetByUser(ctx, req.UserID)
	if err != nil {
		return result, fmt.Errorf("can't get family member: %w", err)
	}
	purchase, err := u.transactions.GetByID(ctx, req.TransactionID)
	if err != nil {
		return result, fmt.Errorf("can't get purchase: %w", err)
	}
	if purchase.FamilyID != member.FamilyID || purchase.Type != entity.WalletTransactionTypePurchase {
		return result, domain.NotFound("purchase not found")
	}
	if member.Role == entity.FamilyRoleChild && (purchase.MemberID != member.ID || purchase.Status != entity.WalletTransactionStatusPending) {
		return result, domain.ForbiddenError()
	}
	if member.Role == entity.FamilyRoleParent && purchase.Status != entity.WalletTransactionStatusPending && purchase.Status != entity.WalletTransactionStatusProcessing {
		return result, domain.Conflict("purchase cannot be cancelled")
	}
	err = u.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := u.members.Release(ctx, purchase.MemberID, purchase.ProductPrice); err != nil {
			return fmt.Errorf("can't release balance: %w", err)
		}
		result, err = u.transactions.MarkCancelled(ctx, purchase.ID, member.ID, u.clock.Now())
		if err != nil {
			return fmt.Errorf("can't cancel purchase: %w", err)
		}
		return nil
	})
	if err != nil {
		return entity.WalletTransaction{}, fmt.Errorf("can't cancel purchase: %w", err)
	}
	return result, nil
}
