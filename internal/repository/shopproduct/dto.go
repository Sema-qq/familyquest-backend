package shopproduct

import (
	"familyquest-backend/internal/domain/entity"
	"github.com/google/uuid"
)

type product struct {
	ID          uuid.UUID `db:"id"`
	FamilyID    uuid.UUID `db:"family_id"`
	Title       string    `db:"title"`
	Description string    `db:"description"`
	Category    string    `db:"category"`
	Price       int64     `db:"price"`
	Active      bool      `db:"active"`
}

func (p product) toEntity() entity.ShopProduct {
	return entity.ShopProduct{ID: entity.ShopProductID(p.ID), FamilyID: entity.FamilyID(p.FamilyID), Title: p.Title, Description: p.Description, Category: entity.ShopProductCategory(p.Category), Price: p.Price, Active: p.Active}
}

type productList []product

func (l productList) toEntities() []entity.ShopProduct {
	result := make([]entity.ShopProduct, len(l))
	for i, p := range l {
		result[i] = p.toEntity()
	}
	return result
}
