package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type GetPortfolioUseCase struct {
	moexRepo    domain.MOEXAssetRepository
	binanceRepo domain.BinanceAssetRepository
	cryptoCli   domain.CryptoClient
	fiatCli     domain.FiatClient
}

func NewGetPortfolioUseCase(
	moexRepo domain.MOEXAssetRepository,
	binanceRepo domain.BinanceAssetRepository,
	cryptoCli domain.CryptoClient,
	fiatCli domain.FiatClient,
) *GetPortfolioUseCase {
	return &GetPortfolioUseCase{
		moexRepo:    moexRepo,
		binanceRepo: binanceRepo,
		cryptoCli:   cryptoCli,
		fiatCli:     fiatCli,
	}
}

func (u *GetPortfolioUseCase) Execute(ctx context.Context) (*domain.Portfolio, error) {
	moexAssets, err := u.moexRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	binanceAssets, err := u.binanceRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	allAssets := append(moexAssets, binanceAssets...)

	var totalBalance float64
	var totalCostBasis float64

	for i, asset := range allAssets {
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

		allAssets[i].MarketPrice = price
		totalBalance += price * asset.Quantity
		totalCostBasis += asset.AveragePrice * asset.Quantity
	}

	totalPnL := totalBalance - totalCostBasis
	totalPnLPercent := 0.0
	if totalCostBasis > 0 {
		totalPnLPercent = (totalPnL / totalCostBasis) * 100
	}

	portfolio := &domain.Portfolio{
		ID: "default",
		Assets: domain.PortfolioAssets{
			MOEX:    moexAssets,
			Binance: binanceAssets,
		},
		TotalBalance:    totalBalance,
		TotalCostBasis:  totalCostBasis,
		TotalPnL:        totalPnL,
		TotalPnLPercent: totalPnLPercent,
		LastSyncAt:      nil,
		AssetCount:      len(allAssets),
	}

	return portfolio, nil
}
