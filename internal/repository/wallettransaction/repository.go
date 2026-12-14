package wallettransaction

import (
	"context"
	_ "embed"
	"errors"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"familyquest-backend/pkg/db"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
)

//go:embed sqls/create_season_credit.sql
var createSeasonCreditSQL string

//go:embed sqls/create_purchase.sql
var createPurchaseSQL string

//go:embed sqls/get_by_id.sql
var getByIDSQL string

//go:embed sqls/list_by_member.sql
var listByMemberSQL string

//go:embed sqls/list_purchases_by_family.sql
var listPurchasesByFamilySQL string

//go:embed sqls/mark_processing.sql
var markProcessingSQL string

//go:embed sqls/mark_completed.sql
var markCompletedSQL string

//go:embed sqls/mark_cancelled.sql
var markCancelledSQL string

type Repository struct{ db db.Conn }

func NewRepository(conn db.Conn) *Repository { return &Repository{db: conn} }
func (r *Repository) CreateSeasonCredit(ctx context.Context, m entity.SeasonCreditCreate) error {
	_, err := r.db.Exec(ctx, createSeasonCreditSQL, m.ID.UUID(), m.MemberID.UUID(), m.SeasonID.UUID(), m.Amount, m.At)
	if err != nil {
		return fmt.Errorf("failed create season credit transaction: %w", err)
	}
	return nil
}
func (r *Repository) CreatePurchase(ctx context.Context, m entity.PurchaseCreate) (entity.WalletTransaction, error) {
	result, err := db.QueryRow[transaction](ctx, r.db, createPurchaseSQL, m.ID.UUID(), m.MemberID.UUID(), m.Product.ID.UUID(), m.Product.Title, m.Product.Description, string(m.Product.Category), m.Product.Price, m.CreatedAt)
	if err != nil {
		return entity.WalletTransaction{}, fmt.Errorf("failed create purchase transaction: %w", err)
	}
	return result.toEntity(), nil
}
func (r *Repository) GetByID(ctx context.Context, id entity.WalletTransactionID) (entity.WalletTransaction, error) {
	result, err := db.QueryRow[transaction](ctx, r.db, getByIDSQL, id.UUID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.WalletTransaction{}, domain.NotFound("purchase not found")
		}
		return entity.WalletTransaction{}, fmt.Errorf("failed get wallet transaction by id: %w", err)
	}
	return result.toEntity(), nil
}
func (r *Repository) ListByMember(ctx context.Context, id entity.FamilyMemberID) ([]entity.WalletTransaction, error) {
	result, err := db.Query[transaction](ctx, r.db, listByMemberSQL, id.UUID())
	if err != nil {
		return nil, fmt.Errorf("failed list wallet transactions: %w", err)
	}
	return transactionList(result).toEntities(), nil
}
func (r *Repository) ListPurchasesByFamily(ctx context.Context, id entity.FamilyID) ([]entity.WalletTransaction, error) {
	result, err := db.Query[transaction](ctx, r.db, listPurchasesByFamilySQL, id.UUID())
	if err != nil {
		return nil, fmt.Errorf("failed list purchases by family: %w", err)
	}
	return transactionList(result).toEntities(), nil
}
func (r *Repository) MarkProcessing(ctx context.Context, id entity.WalletTransactionID, memberID entity.FamilyMemberID, at time.Time) (entity.WalletTransaction, error) {
	return r.update(ctx, markProcessingSQL, id, memberID, at, "process", "purchase must be pending")
}
func (r *Repository) MarkCompleted(ctx context.Context, id entity.WalletTransactionID, memberID entity.FamilyMemberID, at time.Time) (entity.WalletTransaction, error) {
	return r.update(ctx, markCompletedSQL, id, memberID, at, "complete", "purchase must be processing")
}
func (r *Repository) MarkCancelled(ctx context.Context, id entity.WalletTransactionID, memberID entity.FamilyMemberID, at time.Time) (entity.WalletTransaction, error) {
	return r.update(ctx, markCancelledSQL, id, memberID, at, "cancel", "purchase cannot be cancelled")
}
func (r *Repository) update(ctx context.Context, query string, id entity.WalletTransactionID, memberID entity.FamilyMemberID, at time.Time, action, conflictMessage string) (entity.WalletTransaction, error) {
	result, err := db.QueryRow[transaction](ctx, r.db, query, id.UUID(), memberID.UUID(), at)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.WalletTransaction{}, domain.Conflict(conflictMessage)
		}
		return entity.WalletTransaction{}, fmt.Errorf("failed %s purchase: %w", action, err)
	}
	return result.toEntity(), nil
}
