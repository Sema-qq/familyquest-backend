package wallet

import "familyquest-backend/internal/domain/entity"

type toProtocolMapper struct{}

func newToProtocolMapper() toProtocolMapper { return toProtocolMapper{} }
func (m toProtocolMapper) mapWallet(w entity.Wallet) walletResponse {
	return walletResponse{ID: w.ID.String(), Balance: w.Balance, ReservedBalance: w.ReservedBalance, AvailableBalance: w.AvailableBalance()}
}
func (m toProtocolMapper) mapTransactions(items []entity.WalletTransaction) transactionsResponse {
	result := make([]transactionResponse, len(items))
	for i, item := range items {
		result[i] = m.mapTransaction(item)
	}
	return transactionsResponse{Items: result}
}
func (m toProtocolMapper) mapTransaction(t entity.WalletTransaction) transactionResponse {
	result := transactionResponse{ID: t.ID.String(), Type: string(t.Type), Status: string(t.Status), Amount: t.Amount, ProcessingAt: t.ProcessingAt, CompletedAt: t.CompletedAt, CancelledAt: t.CancelledAt, CreatedAt: t.CreatedAt}
	if t.SeasonID != nil {
		id := t.SeasonID.String()
		result.SeasonID = &id
	}
	if t.ProductID != nil {
		result.Product = &productSnapshotResponse{ID: t.ProductID.String(), Title: t.ProductTitle, Description: t.ProductDescription, Category: t.ProductCategory, Price: t.ProductPrice}
	}
	return result
}
