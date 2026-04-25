package usecases

import (
	"context"
	"time"

	"github.com/google/uuid"
	"portfolio-backend/internal/domain"
)

type CreateAssetUseCase struct {
	assetRepo domain.MOEXAssetRepository
}

func NewCreateAssetUseCase(
	assetRepo domain.MOEXAssetRepository,
) *CreateAssetUseCase {
	return &CreateAssetUseCase{
		assetRepo: assetRepo,
	}
}

func (u *CreateAssetUseCase) Execute(
	ctx context.Context,
	ticker, name string,
	typ domain.AssetType,
	quantity, averagePrice float64,
) (*domain.Asset, error) {
	asset := &domain.Asset{
		ID:           uuid.New().String(),
		Ticker:       ticker,
		Name:         name,
		Type:         typ,
		Quantity:     quantity,
		AveragePrice: averagePrice,
		MarketPrice:  0,
		Currency:     "RUB",
		Sector:       "Unknown",
		ShortName:    name,
		PortfolioID:  "default",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := u.assetRepo.Upsert(ctx, asset); err != nil {
		return nil, err
	}

	return asset, nil
}
