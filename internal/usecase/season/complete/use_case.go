package complete

import (
	"context"
	"fmt"
	"time"

	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"

	"github.com/google/uuid"
	"github.com/guregu/null/v6"
)

type FamilyMemberRepository interface {
	GetByUser(ctx context.Context, userID entity.UserID) (entity.FamilyMember, error)
	Credit(ctx context.Context, id entity.FamilyMemberID, amount int64) error
}

type SeasonRepository interface {
	GetByID(ctx context.Context, id entity.SeasonID) (entity.Season, error)
	Update(ctx context.Context, season entity.SeasonUpdate) error
}

type TaskCompletionRepository interface {
	CountSubmittedBySeason(ctx context.Context, seasonID entity.SeasonID) (int64, error)
	ResultsBySeason(ctx context.Context, seasonID entity.SeasonID, memberID *entity.FamilyMemberID) ([]entity.SeasonResult, error)
}

type WalletTransactionRepository interface {
	CreateSeasonCredit(ctx context.Context, model entity.SeasonCreditCreate) error
}
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}
type UUIDGenerator interface{ GenerateV7() uuid.UUID }

type TimeProvider interface {
	Now() time.Time
}

type UseCase struct {
	familyMemberRepository      FamilyMemberRepository
	seasonRepository            SeasonRepository
	taskCompletionRepository    TaskCompletionRepository
	timeProvider                TimeProvider
	walletTransactionRepository WalletTransactionRepository
	txManager                   TxManager
	uuidGenerator               UUIDGenerator
}

func New(
	familyMemberRepository FamilyMemberRepository,
	seasonRepository SeasonRepository,
	taskCompletionRepository TaskCompletionRepository,
	walletTransactionRepository WalletTransactionRepository,
	txManager TxManager,
	timeProvider TimeProvider,
	uuidGenerator UUIDGenerator,
) *UseCase {
	return &UseCase{
		familyMemberRepository:      familyMemberRepository,
		seasonRepository:            seasonRepository,
		taskCompletionRepository:    taskCompletionRepository,
		timeProvider:                timeProvider,
		walletTransactionRepository: walletTransactionRepository,
		txManager:                   txManager,
		uuidGenerator:               uuidGenerator,
	}
}

func (u *UseCase) Complete(ctx context.Context, userID entity.UserID, seasonID entity.SeasonID) (entity.Season, error) {
	member, err := u.familyMemberRepository.GetByUser(ctx, userID)
	if err != nil {
		return entity.Season{}, fmt.Errorf("can't get family member: %w", err)
	}
	if member.Role != entity.FamilyRoleParent {
		return entity.Season{}, domain.ForbiddenError()
	}

	season, err := u.seasonRepository.GetByID(ctx, seasonID)
	if err != nil {
		return entity.Season{}, fmt.Errorf("can't get season: %w", err)
	}
	if season.FamilyID != member.FamilyID {
		return entity.Season{}, domain.NotFound("season not found")
	}

	if season.Status == entity.SeasonStatusCompleted {
		return season, nil
	}
	if season.Status != entity.SeasonStatusActive {
		return entity.Season{}, domain.Conflict("season must be active")
	}

	currentDate, err := u.currentDate(season.Timezone)
	if err != nil {
		return entity.Season{}, err
	}
	if !currentDate.After(season.EndsAt) {
		return entity.Season{}, domain.Conflict("season can be completed only after ends_at")
	}

	submittedCount, err := u.taskCompletionRepository.CountSubmittedBySeason(ctx, season.ID)
	if err != nil {
		return entity.Season{}, fmt.Errorf("can't count submitted task completions: %w", err)
	}
	if submittedCount > 0 {
		return entity.Season{}, domain.Conflict("season has submitted completions")
	}

	now := u.timeProvider.Now()
	if err = u.txManager.WithinTx(ctx, func(ctx context.Context) error {
		results, err := u.taskCompletionRepository.ResultsBySeason(ctx, season.ID, nil)
		if err != nil {
			return fmt.Errorf("can't get season results: %w", err)
		}
		for _, result := range results {
			if result.Points <= 0 {
				continue
			}
			if err = u.walletTransactionRepository.CreateSeasonCredit(ctx, entity.SeasonCreditCreate{ID: entity.WalletTransactionID(u.uuidGenerator.GenerateV7()), MemberID: result.MemberID, SeasonID: season.ID, Amount: result.Points, At: now}); err != nil {
				return fmt.Errorf("can't create season credit: %w", err)
			}
			if err = u.familyMemberRepository.Credit(ctx, result.MemberID, result.Points); err != nil {
				return fmt.Errorf("can't credit family member balance: %w", err)
			}
		}
		if err = u.seasonRepository.Update(ctx, entity.SeasonUpdate{ID: season.ID, Status: null.ValueFrom(entity.SeasonStatusCompleted), CompletedAt: null.ValueFrom(now)}); err != nil {
			return fmt.Errorf("can't update season: %w", err)
		}
		return nil
	}); err != nil {
		return entity.Season{}, fmt.Errorf("can't complete season: %w", err)
	}
	season.Status = entity.SeasonStatusCompleted
	season.Completed = true

	return season, nil
}

func (u *UseCase) currentDate(timezone string) (time.Time, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, fmt.Errorf("can't load season timezone: %w", err)
	}

	now := u.timeProvider.Now().In(location)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), nil
}
