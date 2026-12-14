package shop

import (
	"errors"
	"strings"

	"familyquest-backend/internal/domain/entity"
)

type RequestValidator struct{}

func NewRequestValidator() *RequestValidator { return &RequestValidator{} }
func (v *RequestValidator) ValidateCreateProduct(req createProductRequest) error {
	if strings.TrimSpace(req.Title) == "" {
		return errors.New(`the "title" field is required`)
	}
	if strings.TrimSpace(req.Category) == "" {
		return errors.New(`the "category" field is required`)
	}
	switch entity.ShopProductCategory(req.Category) {
	case entity.ShopProductCategoryGames, entity.ShopProductCategoryMoney:
	default:
		return errors.New(`the "category" field must be one of: games, money`)
	}
	if req.Price <= 0 {
		return errors.New(`the "price" field must be greater than 0`)
	}
	return nil
}
