package get

import (
	"context"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"fmt"
)

type FamilyMemberRepository interface {
	GetByUser(context.Context, entity.UserID) (entity.FamilyMember, error)
}
type UseCase struct {
	members FamilyMemberRepository
}

func New(m FamilyMemberRepository) *UseCase {
	return &UseCase{members: m}
}
func (u *UseCase) Get(ctx context.Context, userID entity.UserID) (entity.Wallet, error) {
	member, err := u.members.GetByUser(ctx, userID)
	if err != nil {
		return entity.Wallet{}, fmt.Errorf("can't get family member: %w", err)
	}
	if member.Role != entity.FamilyRoleChild {
		return entity.Wallet{}, domain.ForbiddenError()
	}
	return entity.Wallet{ID: member.ID, MemberID: member.ID, Balance: member.Balance, ReservedBalance: member.ReservedBalance}, nil
}
