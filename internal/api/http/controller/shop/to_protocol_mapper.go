package shop

import "familyquest-backend/internal/domain/entity"

type toProtocolMapper struct{}

func newToProtocolMapper() toProtocolMapper { return toProtocolMapper{} }
func (m toProtocolMapper) mapProduct(p entity.ShopProduct) productResponse {
	return productResponse{ID: p.ID.String(), Title: p.Title, Description: p.Description, Category: string(p.Category), Price: p.Price, Active: p.Active}
}
func (m toProtocolMapper) mapProducts(items []entity.ShopProduct) productsResponse {
	result := make([]productResponse, len(items))
	for i, p := range items {
		result[i] = m.mapProduct(p)
	}
	return productsResponse{Items: result}
}
func (m toProtocolMapper) mapPurchase(p entity.WalletTransaction) purchaseResponse {
	result := purchaseResponse{ID: p.ID.String(), MemberID: p.MemberID.String(), Status: string(p.Status), Amount: p.Amount, Product: productSnapshotResponse{Title: p.ProductTitle, Description: p.ProductDescription, Category: p.ProductCategory, Price: p.ProductPrice}, ProcessingAt: p.ProcessingAt, CompletedAt: p.CompletedAt, CancelledAt: p.CancelledAt, CreatedAt: p.CreatedAt}
	if p.ProductID != nil {
		result.Product.ID = p.ProductID.String()
	}
	if p.ProcessedBy != nil {
		id := p.ProcessedBy.String()
		result.ProcessedBy = &id
	}
	return result
}
func (m toProtocolMapper) mapPurchases(items []entity.WalletTransaction) purchasesResponse {
	result := make([]purchaseResponse, len(items))
	for i, p := range items {
		result[i] = m.mapPurchase(p)
	}
	return purchasesResponse{Items: result}
}
