package productlist

import (
	"context"
	"familyquest-backend/internal/domain/entity"
	"fmt"
)

type FamilyMemberRepository interface {
	GetByUser(context.Context, entity.UserID) (entity.FamilyMember, error)
}
type ProductRepository interface {
	ListByFamily(context.Context, entity.FamilyID) ([]entity.ShopProduct, error)
}
type UseCase struct {
	members  FamilyMemberRepository
	products ProductRepository
}

func New(m FamilyMemberRepository, p ProductRepository) *UseCase {
	return &UseCase{members: m, products: p}
}
func (u *UseCase) List(ctx context.Context, userID entity.UserID) ([]entity.ShopProduct, error) {
	member, err := u.members.GetByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("can't get family member: %w", err)
	}
	items, err := u.products.ListByFamily(ctx, member.FamilyID)
	if err != nil {
		return nil, fmt.Errorf("can't list shop products: %w", err)
	}
	return items, nil
}
