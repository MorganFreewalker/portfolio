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

	if err := db.AutoMigrate(&persistence.Asset{}); err != nil {
		fmt.Fprintf(os.Stderr, "failed to migrate: %v\n", err)
		os.Exit(1)
	}

	assetRepo := persistence.NewSQLiteDB(db)
	binanceCli := binance.NewBinanceClient()
	moexCli := moex.NewMOEXClient()
	assetEnricher := usecases.NewAssetEnricherService()

	getHistoricalUC := usecases.NewGetHistoricalPricesUseCase(moexCli)
	marketBenchmark := usecases.NewMarketBenchmarkService()
	portfolioAnalytics := usecases.NewPortfolioAnalytics(assetRepo, getHistoricalUC, marketBenchmark)

	handler := api.NewHandler(
		usecases.NewGetPortfolioUseCase(assetRepo, binanceCli, moexCli, assetEnricher),
		usecases.NewSyncAssetsUseCase(assetRepo, moexCli, assetEnricher),
		usecases.NewGetSecuritiesInfoUseCase(moexCli, binanceCli, assetEnricher, assetRepo),
		getHistoricalUC,
		usecases.NewGetDividendsUseCase(moexCli),
		usecases.NewGetBondPaymentsUseCase(moexCli),
		usecases.NewCreateAssetUseCase(assetRepo, assetEnricher),
		usecases.NewUpdateAssetUseCase(assetRepo, assetEnricher),
		usecases.NewDeleteAssetUseCase(assetRepo),
		binanceCli,
		portfolioAnalytics,
	)

	fmt.Println("Server starting on :8080...")
	http.ListenAndServe(":8080", handler)
}
