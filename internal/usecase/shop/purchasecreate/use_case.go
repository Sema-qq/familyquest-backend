package purchasecreate

import (
	"context"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"fmt"
	"github.com/google/uuid"
	"time"
)

type FamilyMemberRepository interface {
	GetByUser(context.Context, entity.UserID) (entity.FamilyMember, error)
	Reserve(context.Context, entity.FamilyMemberID, int64) error
}
type ProductRepository interface {
	GetByID(context.Context, entity.ShopProductID) (entity.ShopProduct, error)
}
type TransactionRepository interface {
	CreatePurchase(context.Context, entity.PurchaseCreate) (entity.WalletTransaction, error)
}
type TxManager interface {
	WithinTx(context.Context, func(context.Context) error) error
}
type UUIDGenerator interface{ GenerateV7() uuid.UUID }
type TimeProvider interface{ Now() time.Time }
type UseCase struct {
	members      FamilyMemberRepository
	products     ProductRepository
	transactions TransactionRepository
	tx           TxManager
	uuids        UUIDGenerator
	clock        TimeProvider
}

func New(m FamilyMemberRepository, p ProductRepository, t TransactionRepository, tx TxManager, u UUIDGenerator, c TimeProvider) *UseCase {
	return &UseCase{m, p, t, tx, u, c}
}
func (u *UseCase) Create(ctx context.Context, req entity.PurchaseRequest) (result entity.WalletTransaction, err error) {
	member, err := u.members.GetByUser(ctx, req.UserID)
	if err != nil {
		return result, fmt.Errorf("can't get family member: %w", err)
	}
	if member.Role != entity.FamilyRoleChild {
		return result, domain.ForbiddenError()
	}
	product, err := u.products.GetByID(ctx, req.ProductID)
	if err != nil {
		return result, fmt.Errorf("can't get shop product: %w", err)
	}
	if product.FamilyID != member.FamilyID || !product.Active {
		return result, domain.NotFound("shop product not found")
	}
	err = u.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := u.members.Reserve(ctx, member.ID, product.Price); err != nil {
			return fmt.Errorf("can't reserve balance: %w", err)
		}
		result, err = u.transactions.CreatePurchase(ctx, entity.PurchaseCreate{ID: entity.WalletTransactionID(u.uuids.GenerateV7()), MemberID: member.ID, Product: product, CreatedAt: u.clock.Now()})
		if err != nil {
			return fmt.Errorf("can't create purchase: %w", err)
		}
		return nil
	})
	if err != nil {
		return entity.WalletTransaction{}, fmt.Errorf("can't request purchase: %w", err)
	}
	return result, nil
}
