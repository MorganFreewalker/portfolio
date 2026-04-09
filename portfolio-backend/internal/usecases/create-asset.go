package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type CreateAssetUseCase struct {
	assetRepo     domain.AssetRepository
	assetEnricher *AssetEnricherService
}

func NewCreateAssetUseCase(
	assetRepo domain.AssetRepository,
	assetEnricher *AssetEnricherService,
) *CreateAssetUseCase {
	return &CreateAssetUseCase{
		assetRepo:     assetRepo,
		assetEnricher: assetEnricher,
	}
}

func (u *CreateAssetUseCase) Execute(
	ctx context.Context,
	ticker, name string,
	typ domain.AssetType,
	quantity, averagePrice float64,
) (*domain.Asset, error) {
	if ticker == "" || name == "" {
		return nil, context.Canceled
	}

	asset := &domain.Asset{
		ID:              "",
		Ticker:          ticker,
		Name:            name,
		Type:            typ,
		Quantity:        quantity,
		AveragePrice:    averagePrice,
		MarketPrice:     0,
		BondCouponValue: nil,
		ShortName:       ticker,
	}

	u.assetEnricher.EnrichAsset(asset)

	if err := u.assetRepo.Upsert(ctx, asset); err != nil {
		return nil, err
	}

	return asset, nil
}
