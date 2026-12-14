package entity

import "github.com/google/uuid"

type ShopProductID uuid.UUID

func (id ShopProductID) String() string  { return id.UUID().String() }
func (id ShopProductID) UUID() uuid.UUID { return uuid.UUID(id) }

type ShopProductCategory string

const (
	ShopProductCategoryGames ShopProductCategory = "games"
	ShopProductCategoryMoney ShopProductCategory = "money"
)

type ShopProduct struct {
	ID          ShopProductID
	FamilyID    FamilyID
	Title       string
	Description string
	Category    ShopProductCategory
	Price       int64
	Active      bool
}

type ShopProductCreate struct {
	ID          ShopProductID
	FamilyID    FamilyID
	Title       string
	Description string
	Category    ShopProductCategory
	Price       int64
}

type ShopProductCreateRequest struct {
	UserID      UserID
	Title       string
	Description string
	Category    ShopProductCategory
	Price       int64
}
