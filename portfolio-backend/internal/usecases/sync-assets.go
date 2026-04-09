package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type SyncAssetsUseCase struct {
	assetRepo     domain.AssetRepository
	moexCli       domain.FiatClient
	assetEnricher *AssetEnricherService
}

func NewSyncAssetsUseCase(
	assetRepo domain.AssetRepository,
	moexCli domain.FiatClient,
	assetEnricher *AssetEnricherService,
) *SyncAssetsUseCase {
	return &SyncAssetsUseCase{
		assetRepo:     assetRepo,
		moexCli:       moexCli,
		assetEnricher: assetEnricher,
	}
}

func (u *SyncAssetsUseCase) Execute(ctx context.Context) (int, []error) {
	securities := []struct {
		ticker    string
		name      string
		assetType domain.AssetType
		quantity  float64
		avgPrice  float64
	}{
		{"SBER", "Sberbank of Russia OJSC", domain.AssetTypeStock, 1000, 250},
		{"GAZP", "Gazprom OJSC", domain.AssetTypeStock, 500, 180},
		{"LKOH", "LUKOIL OJSC", domain.AssetTypeStock, 200, 6000},
		{"ALRS", "ALROSA OJSC", domain.AssetTypeStock, 100, 50},
		{"MAGN", "Magnit OJSC", domain.AssetTypeStock, 50, 2000},
	}

	var synced int
	var errors []error

	for _, sec := range securities {
		upperTicker := sec.ticker

		asset := &domain.Asset{
			ID:           "",
			Ticker:       sec.ticker,
			Name:         sec.name,
			Type:         sec.assetType,
			Quantity:     sec.quantity,
			AveragePrice: sec.avgPrice,
			MarketPrice:  0,
			ShortName:    upperTicker,
		}

		// Enrich with sector and currency from backend business logic
		asset = u.assetEnricher.EnrichAsset(asset)

		price, err := u.moexCli.FetchPrice(ctx, asset.Ticker, asset.Type)
		if err != nil {
			errors = append(errors, err)
			continue
		}

		asset.MarketPrice = price

		if err := u.assetRepo.Upsert(ctx, asset); err != nil {
			errors = append(errors, err)
			continue
		}

		synced++
	}

	return synced, errors
}
