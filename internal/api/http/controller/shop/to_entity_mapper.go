package shop

import "familyquest-backend/internal/domain/entity"

type toEntityMapper struct{}

func newToEntityMapper() toEntityMapper { return toEntityMapper{} }
func (m toEntityMapper) mapCreate(req createProductRequest, userID entity.UserID) entity.ShopProductCreateRequest {
	return entity.ShopProductCreateRequest{UserID: userID, Title: req.Title, Description: req.Description, Category: entity.ShopProductCategory(req.Category), Price: req.Price}
}
