package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type GetPortfolioUseCase struct {
	assetRepo     domain.AssetRepository
	cryptoCli     domain.CryptoClient
	fiatCli       domain.FiatClient
	assetEnricher *AssetEnricherService
}

func NewGetPortfolioUseCase(
	assetRepo domain.AssetRepository,
	cryptoCli domain.CryptoClient,
	fiatCli domain.FiatClient,
	assetEnricher *AssetEnricherService,
) *GetPortfolioUseCase {
	return &GetPortfolioUseCase{
		assetRepo:     assetRepo,
		cryptoCli:     cryptoCli,
		fiatCli:       fiatCli,
		assetEnricher: assetEnricher,
	}
}

func (u *GetPortfolioUseCase) Execute(ctx context.Context) (*domain.Portfolio, error) {
	assets, err := u.assetRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var totalBalance float64
	var totalCostBasis float64

	for i, asset := range assets {
		var price float64
		var err error

		switch asset.Type {
		case domain.AssetTypeCrypto:
			if u.cryptoCli != nil {
				price, err = u.cryptoCli.FetchPrice(ctx, asset.Ticker)
				if err != nil {
					continue
				}
			}
		default:
			if u.fiatCli != nil {
				price, err = u.fiatCli.FetchPrice(ctx, asset.Ticker, asset.Type)
				if err != nil {
					continue
				}
			}
		}

		assets[i].MarketPrice = price
		totalBalance += price * asset.Quantity
		totalCostBasis += asset.AveragePrice * asset.Quantity
	}

	totalPnL := totalBalance - totalCostBasis
	totalPnLPercent := 0.0
	if totalCostBasis > 0 {
		totalPnLPercent = (totalPnL / totalCostBasis) * 100
	}

	portfolio := &domain.Portfolio{
		ID:              "default",
		Assets:          assets,
		TotalBalance:    totalBalance,
		TotalCostBasis:  totalCostBasis,
		TotalPnL:        totalPnL,
		TotalPnLPercent: totalPnLPercent,
		LastSyncAt:      nil,
		AssetCount:      len(assets),
	}

	u.assetEnricher.EnrichPortfolio(portfolio)

	return portfolio, nil
}
