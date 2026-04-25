package usecases

import (
	"context"
	"time"

	"portfolio-backend/internal/domain"
)

type UpdateAssetUseCase struct {
	assetRepo domain.MOEXAssetRepository
}

func NewUpdateAssetUseCase(
	assetRepo domain.MOEXAssetRepository,
) *UpdateAssetUseCase {
	return &UpdateAssetUseCase{
		assetRepo: assetRepo,
	}
}

func (u *UpdateAssetUseCase) Execute(
	ctx context.Context,
	ticker string,
	updates map[string]interface{},
) (*domain.Asset, error) {
	asset, err := u.assetRepo.FindByTicker(ctx, ticker)
	if err != nil {
		return nil, err
	}

	for key, value := range updates {
		switch key {
		case "quantity":
			if v, ok := value.(float64); ok {
				asset.Quantity = v
			}
		case "averagePrice":
			if v, ok := value.(float64); ok {
				asset.AveragePrice = v
			}
		}
	}

	asset.UpdatedAt = time.Now()

	if err := u.assetRepo.Upsert(ctx, asset); err != nil {
		return nil, err
	}

	return asset, nil
}
