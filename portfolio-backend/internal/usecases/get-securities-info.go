package usecases

import (
	"context"
	"fmt"

	"portfolio-backend/internal/domain"
)

type GetSecuritiesInfoUseCase struct {
	moexCli       domain.FiatClient
	binanceCli    domain.CryptoClient
	assetEnricher *AssetEnricherService
}

func NewGetSecuritiesInfoUseCase(
	moexCli domain.FiatClient,
	binanceCli domain.CryptoClient,
	assetEnricher *AssetEnricherService,
) *GetSecuritiesInfoUseCase {
	return &GetSecuritiesInfoUseCase{
		moexCli:       moexCli,
		binanceCli:    binanceCli,
		assetEnricher: assetEnricher,
	}
}

func (u *GetSecuritiesInfoUseCase) Execute(ctx context.Context) ([]domain.Asset, error) {
	securities := []domain.Asset{
		{ID: "", Ticker: "SBER", Name: "Sberbank of Russia OJSC", Type: domain.AssetTypeStock, ShortName: "SBER"},
		{ID: "", Ticker: "GAZP", Name: "Gazprom OJSC", Type: domain.AssetTypeStock, ShortName: "GAZP"},
		{ID: "", Ticker: "LKOH", Name: "LUKOIL OJSC", Type: domain.AssetTypeStock, ShortName: "LKOH"},
		{ID: "", Ticker: "AKRN", Name: "Arkhangelsk Cement Bond", Type: domain.AssetTypeBond, ShortName: "AKRN"},
		{ID: "", Ticker: "SBRB", Name: "Sberbank Bond 001", Type: domain.AssetTypeBond, ShortName: "SBRB"},
		{ID: "", Ticker: "BTC", Name: "Bitcoin", Type: domain.AssetTypeCrypto, ShortName: "BTC"},
	}

	for i, asset := range securities {
		var price float64
		var err error

		switch asset.Type {
		case domain.AssetTypeCrypto:
			if u.binanceCli != nil {
				price, err = u.binanceCli.FetchPrice(ctx, asset.Ticker)
			}
		default:
			if u.moexCli != nil {
				price, err = u.moexCli.FetchPrice(ctx, asset.Ticker, asset.Type)
			}
		}

		if err != nil {
			fmt.Printf("failed to fetch price for %s: %v\n", asset.Ticker, err)
			continue
		}

		securities[i].MarketPrice = price
		securities[i] = *u.assetEnricher.EnrichAsset(&securities[i])
	}

	return securities, nil
}
