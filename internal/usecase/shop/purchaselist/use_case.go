package purchaselist

import (
	"context"
	"familyquest-backend/internal/domain/entity"
	"fmt"
)

type FamilyMemberRepository interface {
	GetByUser(context.Context, entity.UserID) (entity.FamilyMember, error)
}
type TransactionRepository interface {
	ListByMember(context.Context, entity.FamilyMemberID) ([]entity.WalletTransaction, error)
	ListPurchasesByFamily(context.Context, entity.FamilyID) ([]entity.WalletTransaction, error)
}
type UseCase struct {
	members      FamilyMemberRepository
	transactions TransactionRepository
}

func New(m FamilyMemberRepository, t TransactionRepository) *UseCase {
	return &UseCase{m, t}
}
func (u *UseCase) List(ctx context.Context, userID entity.UserID) ([]entity.WalletTransaction, error) {
	member, err := u.members.GetByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("can't get family member: %w", err)
	}
	var result []entity.WalletTransaction
	if member.Role == entity.FamilyRoleParent {
		result, err = u.transactions.ListPurchasesByFamily(ctx, member.FamilyID)
	} else {
		result, err = u.transactions.ListByMember(ctx, member.ID)
	}
	if err != nil {
		return nil, fmt.Errorf("can't list purchases: %w", err)
	}
	filtered := make([]entity.WalletTransaction, 0, len(result))
	for _, item := range result {
		if item.Type == entity.WalletTransactionTypePurchase {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}
