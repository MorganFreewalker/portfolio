package usecases

import (
	"context"
	"fmt"

	"portfolio-backend/internal/domain"
)

type SyncAssetsUseCase struct {
	moexRepo    domain.MOEXAssetRepository
	binanceRepo domain.BinanceAssetRepository
	cryptoCli   domain.CryptoClient
	fiatCli     domain.FiatClient
}

func NewSyncAssetsUseCase(
	moexRepo domain.MOEXAssetRepository,
	binanceRepo domain.BinanceAssetRepository,
	cryptoCli domain.CryptoClient,
	fiatCli domain.FiatClient,
) *SyncAssetsUseCase {
	return &SyncAssetsUseCase{
		moexRepo:    moexRepo,
		binanceRepo: binanceRepo,
		cryptoCli:   cryptoCli,
		fiatCli:     fiatCli,
	}
}

func (u *SyncAssetsUseCase) Execute(ctx context.Context) (int, []error) {
	moexAssets, err := u.moexRepo.FindAll(ctx)
	if err != nil {
		return 0, []error{err}
	}

	binanceAssets, err := u.binanceRepo.FindAll(ctx)
	if err != nil {
		return 0, []error{err}
	}

	allAssets := append(moexAssets, binanceAssets...)
	synced := 0
	var errs []error

	for i, asset := range allAssets {
		var price float64
		var err error

		switch asset.Type {
		case domain.AssetTypeCrypto:
			if u.cryptoCli != nil {
				price, err = u.cryptoCli.FetchPrice(ctx, asset.Ticker)
			}
		default:
			if u.fiatCli != nil {
				price, err = u.fiatCli.FetchPrice(ctx, asset.Ticker, asset.Type)
			}
		}

		if err != nil {
			errs = append(errs, fmt.Errorf("failed to fetch price for %s: %w", asset.Ticker, err))
			continue
		}

		asset.MarketPrice = price

		// For MOEX assets, use MOEX repo
		if asset.Type != domain.AssetTypeCrypto {
			if err := u.moexRepo.Upsert(ctx, &allAssets[i]); err != nil {
				errs = append(errs, fmt.Errorf("failed to upsert %s: %w", asset.Ticker, err))
				continue
			}
		} else {
			// For crypto, use Binance repo
			if err := u.binanceRepo.Upsert(ctx, &allAssets[i]); err != nil {
				errs = append(errs, fmt.Errorf("failed to upsert %s: %w", asset.Ticker, err))
				continue
			}
		}

		synced++
	}

	return synced, errs
}
