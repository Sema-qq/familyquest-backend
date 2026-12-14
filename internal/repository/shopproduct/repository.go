package shopproduct

import (
	"context"
	_ "embed"
	"errors"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"familyquest-backend/pkg/db"
	"fmt"
	"github.com/jackc/pgx/v5"
)

//go:embed sqls/create.sql
var createSQL string

//go:embed sqls/get_by_id.sql
var getByIDSQL string

//go:embed sqls/list_by_family.sql
var listByFamilySQL string

type Repository struct{ db db.Conn }

func NewRepository(conn db.Conn) *Repository { return &Repository{db: conn} }
func (r *Repository) Create(ctx context.Context, p entity.ShopProductCreate) (entity.ShopProduct, error) {
	result, err := db.QueryRow[product](ctx, r.db, createSQL, p.ID.UUID(), p.FamilyID.UUID(), p.Title, p.Description, string(p.Category), p.Price)
	if err != nil {
		return entity.ShopProduct{}, fmt.Errorf("failed create shop product: %w", err)
	}
	return result.toEntity(), nil
}
func (r *Repository) GetByID(ctx context.Context, id entity.ShopProductID) (entity.ShopProduct, error) {
	result, err := db.QueryRow[product](ctx, r.db, getByIDSQL, id.UUID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.ShopProduct{}, domain.NotFound("shop product not found")
		}
		return entity.ShopProduct{}, fmt.Errorf("failed get shop product by id: %w", err)
	}
	return result.toEntity(), nil
}
func (r *Repository) ListByFamily(ctx context.Context, id entity.FamilyID) ([]entity.ShopProduct, error) {
	result, err := db.Query[product](ctx, r.db, listByFamilySQL, id.UUID())
	if err != nil {
		return nil, fmt.Errorf("failed list shop products by family: %w", err)
	}
	return productList(result).toEntities(), nil
}
