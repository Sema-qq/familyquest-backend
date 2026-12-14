package transactionlist

import (
	"context"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"fmt"
)

type FamilyMemberRepository interface {
	GetByUser(context.Context, entity.UserID) (entity.FamilyMember, error)
}
type TransactionRepository interface {
	ListByMember(context.Context, entity.FamilyMemberID) ([]entity.WalletTransaction, error)
}
type UseCase struct {
	members      FamilyMemberRepository
	transactions TransactionRepository
}

func New(m FamilyMemberRepository, t TransactionRepository) *UseCase {
	return &UseCase{members: m, transactions: t}
}
func (u *UseCase) List(ctx context.Context, userID entity.UserID) ([]entity.WalletTransaction, error) {
	member, err := u.members.GetByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("can't get family member: %w", err)
	}
	if member.Role != entity.FamilyRoleChild {
		return nil, domain.ForbiddenError()
	}
	items, err := u.transactions.ListByMember(ctx, member.ID)
	if err != nil {
		return nil, fmt.Errorf("can't list wallet transactions: %w", err)
	}
	return items, nil
}
