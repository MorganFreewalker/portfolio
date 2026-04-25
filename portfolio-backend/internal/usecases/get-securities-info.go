package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type GetSecuritiesInfoUseCase struct {
	moexCli domain.FiatClient
}

func NewGetSecuritiesInfoUseCase(
	moexCli domain.FiatClient,
) *GetSecuritiesInfoUseCase {
	return &GetSecuritiesInfoUseCase{
		moexCli: moexCli,
	}
}

func (u *GetSecuritiesInfoUseCase) Execute(ctx context.Context) ([]domain.Asset, error) {
	if fetcher, ok := u.moexCli.(domain.SecuritiesFetcher); ok {
		return fetcher.FetchSecurities(ctx, "")
	}
	return nil, nil
}

func (u *GetSecuritiesInfoUseCase) FetchAllTickers(ctx context.Context, query string) ([]domain.TickerInfo, error) {
	if fetcher, ok := u.moexCli.(domain.SecuritiesFetcher); ok {
		assets, err := fetcher.FetchSecurities(ctx, query)
		if err != nil {
			return nil, err
		}
		tickers := make([]domain.TickerInfo, len(assets))
		for i, a := range assets {
			tickers[i] = domain.TickerInfo{
				SecID:     a.Ticker,
				ShortName: a.ShortName,
				Name:      a.Name,
				Type:      string(a.Type),
				IsTraded:  true,
			}
		}
		return tickers, nil
	}
	return nil, nil
}

func (u *GetSecuritiesInfoUseCase) FetchAssetInfo(ctx context.Context, ticker string, assetType domain.AssetType) (*domain.Asset, error) {
	asset := &domain.Asset{
		Ticker: ticker,
		Name:   ticker,
		Type:   assetType,
	}

	if fetcher, ok := u.moexCli.(domain.SecuritiesFetcher); ok {
		securities, err := fetcher.FetchSecurities(ctx, ticker)
		if err == nil && len(securities) > 0 && securities[0].Ticker == ticker {
			asset.Name = securities[0].Name
			asset.Type = securities[0].Type
			asset.ShortName = securities[0].ShortName
		}
	}

	if u.moexCli != nil {
		var price float64
		var err error
		price, err = u.moexCli.FetchPrice(ctx, ticker, assetType)
		if err == nil {
			asset.MarketPrice = price
		}
	}

	return asset, nil
}
