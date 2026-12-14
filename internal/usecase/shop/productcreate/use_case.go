package productcreate

import (
	"context"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"fmt"
	"github.com/google/uuid"
)

type FamilyMemberRepository interface {
	GetByUser(context.Context, entity.UserID) (entity.FamilyMember, error)
}
type ProductRepository interface {
	Create(context.Context, entity.ShopProductCreate) (entity.ShopProduct, error)
}
type UUIDGenerator interface{ GenerateV7() uuid.UUID }
type UseCase struct {
	members  FamilyMemberRepository
	products ProductRepository
	uuids    UUIDGenerator
}

func New(m FamilyMemberRepository, p ProductRepository, u UUIDGenerator) *UseCase {
	return &UseCase{members: m, products: p, uuids: u}
}
func (u *UseCase) Create(ctx context.Context, req entity.ShopProductCreateRequest) (entity.ShopProduct, error) {
	member, err := u.members.GetByUser(ctx, req.UserID)
	if err != nil {
		return entity.ShopProduct{}, fmt.Errorf("can't get family member: %w", err)
	}
	if member.Role != entity.FamilyRoleParent {
		return entity.ShopProduct{}, domain.ForbiddenError()
	}
	result, err := u.products.Create(ctx, entity.ShopProductCreate{ID: entity.ShopProductID(u.uuids.GenerateV7()), FamilyID: member.FamilyID, Title: req.Title, Description: req.Description, Category: req.Category, Price: req.Price})
	if err != nil {
		return entity.ShopProduct{}, fmt.Errorf("can't create shop product: %w", err)
	}
	return result, nil
}
