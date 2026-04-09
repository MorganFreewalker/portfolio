package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type UpdateAssetUseCase struct {
	assetRepo     domain.AssetRepository
	assetEnricher *AssetEnricherService
}

func NewUpdateAssetUseCase(
	assetRepo domain.AssetRepository,
	assetEnricher *AssetEnricherService,
) *UpdateAssetUseCase {
	return &UpdateAssetUseCase{
		assetRepo:     assetRepo,
		assetEnricher: assetEnricher,
	}
}

func (u *UpdateAssetUseCase) Execute(ctx context.Context, id string, updates map[string]interface{}) (*domain.Asset, error) {
	asset, err := u.assetRepo.FindByTicker(ctx, id)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, context.Canceled
	}

	if v, ok := updates["quantity"].(float64); ok {
		asset.Quantity = v
	}
	if v, ok := updates["averagePrice"].(float64); ok {
		asset.AveragePrice = v
	}

	if err := u.assetRepo.Upsert(ctx, asset); err != nil {
		return nil, err
	}

	return asset, nil
}
