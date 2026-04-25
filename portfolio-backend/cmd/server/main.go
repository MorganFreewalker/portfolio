package main

import (
	"fmt"
	"net/http"
	"os"

	"portfolio-backend/internal/api"
	"portfolio-backend/internal/clients/binance"
	"portfolio-backend/internal/clients/moex"
	"portfolio-backend/internal/persistence"
	"portfolio-backend/internal/usecases"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("portfolio.db"), &gorm.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to connect database: %v\n", err)
		os.Exit(1)
	}

	if err := db.AutoMigrate(
		&persistence.MOEXMarketInfo{},
		&persistence.BinanceMarketInfo{},
		&persistence.MOEXPosition{},
		&persistence.BinancePosition{},
	); err != nil {
		fmt.Fprintf(os.Stderr, "failed to migrate: %v\n", err)
		os.Exit(1)
	}

	moexPortfolioRepo := persistence.NewMoexPortfolioRepository(db)
	binancePortfolioRepo := persistence.NewBinancePortfolioRepository(db)

	moexCli := moex.NewMOEXClient()
	binanceCli := binance.NewBinanceClient()

	getHistoricalUC := usecases.NewGetHistoricalPricesUseCase(moexCli)
	marketBenchmark := usecases.NewMarketBenchmarkService()
	portfolioAnalytics := usecases.NewPortfolioAnalytics(moexPortfolioRepo, getHistoricalUC, marketBenchmark)

	handler := api.NewHandler(
		usecases.NewGetPortfolioUseCase(moexPortfolioRepo, binancePortfolioRepo, binanceCli, moexCli),
		usecases.NewSyncAssetsUseCase(moexPortfolioRepo, binancePortfolioRepo, binanceCli, moexCli),
		usecases.NewGetSecuritiesInfoUseCase(moexCli),
		getHistoricalUC,
		usecases.NewGetDividendsUseCase(moexCli),
		usecases.NewGetBondPaymentsUseCase(moexCli),
		usecases.NewCreateAssetUseCase(moexPortfolioRepo),
		usecases.NewUpdateAssetUseCase(moexPortfolioRepo),
		usecases.NewDeleteAssetUseCase(moexPortfolioRepo),
		binanceCli,
		portfolioAnalytics,
	)

	fmt.Println("Server starting on :8080...")
	http.ListenAndServe(":8080", handler)
}
