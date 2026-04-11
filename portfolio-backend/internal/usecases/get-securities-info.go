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
	assetRepo     domain.AssetRepository
}

func NewGetSecuritiesInfoUseCase(
	moexCli domain.FiatClient,
	binanceCli domain.CryptoClient,
	assetEnricher *AssetEnricherService,
	assetRepo domain.AssetRepository,
) *GetSecuritiesInfoUseCase {
	return &GetSecuritiesInfoUseCase{
		moexCli:       moexCli,
		binanceCli:    binanceCli,
		assetEnricher: assetEnricher,
		assetRepo:     assetRepo,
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

func (u *GetSecuritiesInfoUseCase) FetchAllTickers(ctx context.Context, query string) ([]domain.TickerInfo, error) {
	if u.assetRepo != nil {
		asset, err := u.assetRepo.FindByTicker(ctx, query)
		if err == nil && asset != nil {
			return []domain.TickerInfo{{SecID: asset.Ticker, ShortName: asset.ShortName, Name: asset.Name, Type: string(asset.Type), IsTraded: true}}, nil
		}
	}

	fetcher, ok := u.moexCli.(domain.SecuritiesFetcher)
	if !ok {
		return nil, fmt.Errorf("MOEX client does not support fetching securities")
	}

	assets, err := fetcher.FetchSecurities(ctx, query)
	if err != nil {
		return nil, err
	}

	tickers := make([]domain.TickerInfo, len(assets))
	for i, asset := range assets {
		tickers[i] = domain.TickerInfo{
			SecID:     asset.Ticker,
			ShortName: asset.ShortName,
			Name:      asset.Name,
			Type:      string(asset.Type),
			IsTraded:  true,
		}
	}

	return tickers, nil
}

func (u *GetSecuritiesInfoUseCase) FetchAssetInfo(ctx context.Context, ticker string, assetType domain.AssetType) (*domain.Asset, error) {
	asset := &domain.Asset{
		Ticker: ticker,
		Name:   ticker,
		Type:   assetType,
	}

	if fetcher, ok := u.moexCli.(domain.SecuritiesFetcher); ok {
		securities, err := fetcher.FetchSecurities(ctx, ticker)
		if err == nil && len(securities) > 0 {
			for _, sec := range securities {
				if sec.Ticker == ticker {
					asset.Name = sec.Name
					break
				}
			}
		}
	}

	if u.moexCli != nil || u.binanceCli != nil {
		var price float64
		var err error

		if assetType == domain.AssetTypeCrypto && u.binanceCli != nil {
			price, err = u.binanceCli.FetchPrice(ctx, ticker)
		} else if u.moexCli != nil {
			price, err = u.moexCli.FetchPrice(ctx, ticker, assetType)
		}

		if err == nil {
			asset.MarketPrice = price
		}
	}

	return asset, nil
}
