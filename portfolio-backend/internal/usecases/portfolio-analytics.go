package usecases

import (
	"context"
	"fmt"
	"math"
	"sort"

	"portfolio-backend/internal/domain"
)

// RiskMetrics represents portfolio risk analysis
type RiskMetrics struct {
	StandardDeviation   float64 `json:"standard_deviation"`   // Annualized volatility (%)
	EstimatedVolatility float64 `json:"estimated_volatility"` // Simplified volatility estimate (%)
	RiskLevel           string  `json:"risk_level"`           // Low/Medium/High
	MaximumDrawdown     float64 `json:"maximum_drawdown"`     // Max drawdown (%)
	SharpeRatio         float64 `json:"sharpe_ratio"`         // Risk-adjusted return
	Beta                float64 `json:"beta"`                 // Market sensitivity
	Alpha               float64 `json:"alpha"`                // Excess return vs benchmark
	SortinoRatio        float64 `json:"sortino_ratio"`        // Downside risk-adjusted return
}

// SectorMetrics represents sector allocation analysis
type SectorMetrics struct {
	Sectors         []SectorAllocation `json:"sectors"`
	TopSector       string             `json:"top_sector"`
	TopSectorWeight float64            `json:"top_sector_weight"`
}

type SectorAllocation struct {
	Sector     string  `json:"sector"`
	Weight     float64 `json:"weight"` // % of portfolio
	Value      float64 `json:"value"`  // Total value in sector
	AssetCount int     `json:"asset_count"`
}

// DividendMetrics represents dividend income analysis
type DividendMetrics struct {
	AnnualDividendYield  float64      `json:"annual_dividend_yield"`  // % yield
	AnnualDividendIncome float64      `json:"annual_dividend_income"` // Total annual income
	ExDividends          []ExDividend `json:" upcoming_dividends"`
}

type ExDividend struct {
	Ticker          string  `json:"ticker"`
	PaymentDate     string  `json:"payment_date"`
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency"`
	Yield           float64 `json:"yield"`
	AnnualizedYield float64 `json:"annualized_yield"`
}

// TrendMetrics represents technical analysis indicators
type TrendMetrics struct {
	SMA20  float64 `json:"sma20"`  // 20-day Simple Moving Average
	SMA50  float64 `json:"sma50"`  // 50-day Simple Moving Average
	SMA200 float64 `json:"sma200"` // 200-day Simple Moving Average
	RSI14  float64 `json:"rsi14"`  // 14-day Relative Strength Index
	MACD   float64 `json:"macd"`   // MACD line
}

// PortfolioAnalytics service for comprehensive portfolio analysis
type PortfolioAnalytics struct {
	assetRepo       domain.AssetRepository
	getHistoricalUC *GetHistoricalPricesUseCase
	marketBenchmark *MarketBenchmarkService
}

// NewPortfolioAnalytics creates a new analytics service
func NewPortfolioAnalytics(
	assetRepo domain.AssetRepository,
	getHistoricalUC *GetHistoricalPricesUseCase,
	marketBenchmark *MarketBenchmarkService,
) *PortfolioAnalytics {
	return &PortfolioAnalytics{
		assetRepo:       assetRepo,
		getHistoricalUC: getHistoricalUC,
		marketBenchmark: marketBenchmark,
	}
}

// MarketBenchmarkService handles benchmark comparisons
type MarketBenchmarkService struct {
	marketPrices map[string][]float64
}

// NewMarketBenchmarkService creates a new market benchmark service
func NewMarketBenchmarkService() *MarketBenchmarkService {
	return &MarketBenchmarkService{
		marketPrices: make(map[string][]float64),
	}
}

// CalculateRiskMetrics calculates comprehensive risk metrics for a portfolio
func (a *PortfolioAnalytics) CalculateRiskMetrics(ctx context.Context, portfolio *domain.Portfolio) (*RiskMetrics, error) {
	totalAssets := len(portfolio.Assets.MOEX) + len(portfolio.Assets.Binance)
	if totalAssets == 0 {
		return &RiskMetrics{
			RiskLevel: "Unknown",
		}, nil
	}

	// Get historical prices for all assets
	historicalPrices, err := a.getHistoricalPricesForPortfolio(ctx, portfolio)
	if err != nil {
		return nil, fmt.Errorf("failed to get historical prices: %w", err)
	}

	// Calculate portfolio returns series
	portfolioReturns, err := a.calculatePortfolioReturns(historicalPrices, portfolio)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate returns: %w", err)
	}

	// Calculate standard deviation (volatility)
	annualizedVolatility := a.calculateStandardDeviation(portfolioReturns)

	// Calculate maximum drawdown
	maxDrawdown := a.calculateMaxDrawdown(portfolioReturns)

	// Calculate Sharpe ratio (assuming 2% risk-free rate)
	sharpeRatio := a.calculateSharpeRatio(portfolioReturns, 0.02/252)

	// Calculate Sortino ratio (downside deviation)
	sortinoRatio := a.calculateSortinoRatio(portfolioReturns, 0.02/252)

	// Calculate beta (market correlation)
	beta, err := a.calculateBeta(portfolioReturns)
	if err != nil {
		beta = 0 // Default to neutral if market data unavailable
	}

	// Calculate alpha (excess return)
	alpha := a.calculateAlpha(sharpeRatio, beta)

	// Determine risk level based on volatility
	riskLevel := a.determineRiskLevel(annualizedVolatility)

	// Simplified volatility estimate for frontend
	estimatedVolatility := annualizedVolatility * 100

	return &RiskMetrics{
		StandardDeviation:   annualizedVolatility * 100,
		EstimatedVolatility: estimatedVolatility,
		RiskLevel:           riskLevel,
		MaximumDrawdown:     maxDrawdown,
		SharpeRatio:         sharpeRatio,
		Beta:                beta,
		Alpha:               alpha,
		SortinoRatio:        sortinoRatio,
	}, nil
}

// CalculateSectorMetrics calculates sector allocation breakdown
func (a *PortfolioAnalytics) CalculateSectorMetrics(portfolio *domain.Portfolio) *SectorMetrics {
	allAssets := portfolio.Assets.GetAllAssets()
	if len(allAssets) == 0 {
		return &SectorMetrics{}
	}

	sectorData := make(map[string]*SectorAllocation)

	for _, asset := range allAssets {
		value := asset.MarketPrice * asset.Quantity
		sector := asset.Sector
		if sector == "" {
			sector = "Unknown"
		}

		if sectorData[sector] == nil {
			sectorData[sector] = &SectorAllocation{
				Sector:     sector,
				AssetCount: 0,
			}
		}

		sectorData[sector].Value += value
		sectorData[sector].AssetCount++
	}

	var sectors []SectorAllocation
	totalValue := portfolio.TotalBalance
	topSector := ""
	topWeight := 0.0

	for _, alloc := range sectorData {
		alloc.Weight = (alloc.Value / totalValue) * 100
		sectors = append(sectors, *alloc)

		if alloc.Weight > topWeight {
			topWeight = alloc.Weight
			topSector = alloc.Sector
		}
	}

	// Sort by weight descending
	sort.Slice(sectors, func(i, j int) bool {
		return sectors[i].Weight > sectors[j].Weight
	})

	return &SectorMetrics{
		Sectors:         sectors,
		TopSector:       topSector,
		TopSectorWeight: topWeight,
	}
}

// CalculateDividendMetrics calculates dividend income analysis
func (a *PortfolioAnalytics) CalculateDividendMetrics(ctx context.Context, portfolio *domain.Portfolio, client domain.DividendsClient) (*DividendMetrics, error) {
	allAssets := portfolio.Assets.GetAllAssets()
	if len(allAssets) == 0 {
		return &DividendMetrics{}, nil
	}

	var totalAnnualDividends float64
	var upcomingDividends []ExDividend

	for _, asset := range allAssets {
		dividends, err := client.GetDividends(ctx, asset.Ticker)
		if err != nil {
			continue // Skip assets without dividend data
		}

		if len(dividends.Dividends) == 0 {
			continue
		}

		// Calculate annualized dividend from latest payment
		payment := dividends.Dividends[0]
		annualizedYield := a.estimateAnnualizedYield(asset, payment)

		annualDividend := payment.Value * asset.Quantity * 4 // Quarterly estimate
		totalAnnualDividends += annualDividend

		// Calculate upcoming ex-dividend date
		price := asset.MarketPrice
		if price == 0 {
			price = asset.AveragePrice
		}
		yield := (payment.Value * 4 / price) * 100

		upcomingDividends = append(upcomingDividends, ExDividend{
			Ticker:          asset.Ticker,
			PaymentDate:     payment.RegistryCloseDate,
			Amount:          payment.Value,
			Currency:        payment.CurrencyID,
			Yield:           yield,
			AnnualizedYield: annualizedYield,
		})
	}

	// Sort upcoming dividends by date
	sort.Slice(upcomingDividends, func(i, j int) bool {
		return upcomingDividends[i].PaymentDate < upcomingDividends[j].PaymentDate
	})

	// Limit to top 5
	if len(upcomingDividends) > 5 {
		upcomingDividends = upcomingDividends[:5]
	}

	// Calculate yield percentage
	yield := 0.0
	if portfolio.TotalCostBasis > 0 {
		yield = (totalAnnualDividends / portfolio.TotalCostBasis) * 100
	}

	return &DividendMetrics{
		AnnualDividendYield:  yield,
		AnnualDividendIncome: totalAnnualDividends,
		ExDividends:          upcomingDividends,
	}, nil
}

// estimateAnnualizedYield estimates the annualized dividend yield for an asset
func (a *PortfolioAnalytics) estimateAnnualizedYield(asset domain.Asset, payment domain.Dividend) float64 {
	// Assume quarterly dividends and multiply by 4
	annualized := payment.Value * 4

	price := asset.MarketPrice
	if price == 0 {
		price = asset.AveragePrice
	}
	if price == 0 {
		return 0
	}

	return (annualized / price) * 100
}

// CalculateTrendMetrics calculates technical indicators for portfolio
func (a *PortfolioAnalytics) CalculateTrendMetrics(ctx context.Context, portfolio *domain.Portfolio) (*TrendMetrics, error) {
	allAssets := portfolio.Assets.GetAllAssets()
	if len(allAssets) == 0 {
		return &TrendMetrics{}, nil
	}

	// Get historical prices for the portfolio (weighted average)
	historicalPrices, err := a.getHistoricalPricesForPortfolio(ctx, portfolio)
	if err != nil || len(historicalPrices) == 0 {
		return &TrendMetrics{}, nil
	}

	// Calculate SMAs
	sma20 := a.calculateSMA(historicalPrices, 20)
	sma50 := a.calculateSMA(historicalPrices, 50)
	sma200 := a.calculateSMA(historicalPrices, 200)

	// Calculate RSI
	rsi14 := a.calculateRSI(historicalPrices, 14)

	// Calculate MACD
	macd := a.calculateMACD(historicalPrices)

	return &TrendMetrics{
		SMA20:  sma20,
		SMA50:  sma50,
		SMA200: sma200,
		RSI14:  rsi14,
		MACD:   macd,
	}, nil
}

// Helper functions for calculations

func (a *PortfolioAnalytics) getHistoricalPricesForPortfolio(ctx context.Context, portfolio *domain.Portfolio) ([]float64, error) {
	allAssets := portfolio.Assets.GetAllAssets()
	if len(allAssets) == 0 {
		return nil, nil
	}

	// Get historical data for each asset and weight by portfolio allocation
	// For simplicity, we'll use the first asset's historical data
	// In production, you'd want to weight all assets properly

	if len(allAssets) > 0 {
		var firstValidAsset *domain.Asset
		for _, asset := range allAssets {
			if asset.Ticker != "" {
				firstValidAsset = &asset
				break
			}
		}

		if firstValidAsset != nil {
			historical, err := a.getHistoricalUC.Execute(ctx, firstValidAsset.Ticker, "1", "", "")
			if err != nil {
				return nil, err
			}

			prices := make([]float64, len(historical.Prices))
			for i, p := range historical.Prices {
				prices[i] = p.Close
			}
			return prices, nil
		}
	}

	return nil, nil
}

func (a *PortfolioAnalytics) calculatePortfolioReturns(historicalPrices []float64, portfolio *domain.Portfolio) ([]float64, error) {
	if len(historicalPrices) < 2 {
		return nil, nil
	}

	returns := make([]float64, len(historicalPrices)-1)
	for i := 1; i < len(historicalPrices); i++ {
		if historicalPrices[i-1] != 0 {
			returns[i-1] = (historicalPrices[i] - historicalPrices[i-1]) / historicalPrices[i-1]
		}
	}
	return returns, nil
}

func (a *PortfolioAnalytics) calculateStandardDeviation(returns []float64) float64 {
	if len(returns) == 0 {
		return 0
	}

	// Calculate mean
	var sum float64
	for _, r := range returns {
		sum += r
	}
	mean := sum / float64(len(returns))

	// Calculate variance
	var variance float64
	for _, r := range returns {
		variance += math.Pow(r-mean, 2)
	}
	variance /= float64(len(returns))

	// Annualize (multiply by sqrt(252) trading days)
	annualized := math.Sqrt(variance) * math.Sqrt(252)

	return annualized
}

func (a *PortfolioAnalytics) calculateMaxDrawdown(returns []float64) float64 {
	if len(returns) == 0 {
		return 0
	}

	// Calculate cumulative returns
	cumulative := 1.0
	maxCumulative := 1.0
	maxDrawdown := 0.0

	for _, r := range returns {
		cumulative *= (1 + r)
		if cumulative > maxCumulative {
			maxCumulative = cumulative
		}

		drawdown := (maxCumulative - cumulative) / maxCumulative
		if drawdown > maxDrawdown {
			maxDrawdown = drawdown
		}
	}

	return maxDrawdown * 100 // Convert to percentage
}

func (a *PortfolioAnalytics) calculateSharpeRatio(returns []float64, riskFreeRate float64) float64 {
	if len(returns) == 0 {
		return 0
	}

	// Calculate mean return
	var sum float64
	for _, r := range returns {
		sum += r
	}
	mean := sum / float64(len(returns))

	// Calculate standard deviation
	stdDev := a.calculateStandardDeviation(returns)

	if stdDev == 0 {
		return 0
	}

	// Annualize and calculate Sharpe
	annualizedReturn := mean * 252
	annualizedStdDev := stdDev * math.Sqrt(252)

	sharpe := (annualizedReturn - riskFreeRate*252) / annualizedStdDev

	return sharpe
}

func (a *PortfolioAnalytics) calculateSortinoRatio(returns []float64, riskFreeRate float64) float64 {
	if len(returns) == 0 {
		return 0
	}

	// Calculate returns below threshold ( downside )
	var downsideReturns []float64
	for _, r := range returns {
		if r < riskFreeRate {
			downsideReturns = append(downsideReturns, r)
		}
	}

	if len(downsideReturns) == 0 {
		return 0
	}

	// Calculate downside deviation
	var sum float64
	for _, r := range downsideReturns {
		sum += math.Pow(r-riskFreeRate, 2)
	}
	downsideDeviation := math.Sqrt(sum/float64(len(downsideReturns))) * math.Sqrt(252)

	if downsideDeviation == 0 {
		return 0
	}

	// Calculate annualized return
	var sumReturns float64
	for _, r := range returns {
		sumReturns += r
	}
	annualizedReturn := (sumReturns / float64(len(returns))) * 252

	sortino := (annualizedReturn - riskFreeRate*252) / downsideDeviation

	return sortino
}

func (a *PortfolioAnalytics) calculateBeta(portfolioReturns []float64) (float64, error) {
	// In a real implementation, you'd compare against a market benchmark index
	// For now, use a simplified approach based on portfolio volatility

	if len(portfolioReturns) == 0 {
		return 0, nil
	}

	// Simplified beta: assume market volatility is 15% and correlation is derived from portfolio
	marketVolatility := 0.15 / math.Sqrt(252) // Daily market volatility
	portfolioVolatility := a.calculateStandardDeviation(portfolioReturns)

	// Simplified correlation estimate based on asset types
	// This would be more complex in production with actual market data

	if marketVolatility == 0 {
		return 0, nil
	}

	beta := (portfolioVolatility / marketVolatility) * 0.8 // Simplified

	return beta, nil
}

func (a *PortfolioAnalytics) calculateAlpha(sharpeRatio, beta float64) float64 {
	// Simplified alpha calculation
	// Alpha = Portfolio Return - [Risk-Free Rate + Beta * (Market Return - Risk-Free Rate)]

	// Assume portfolio return from Sharpe ratio
	// This is a simplified estimation
	estimatedPortfolioReturn := sharpeRatio * 0.15 // Rough estimate

	riskFreeRate := 0.02
	marketReturn := 0.08

	alpha := estimatedPortfolioReturn - (riskFreeRate + beta*(marketReturn-riskFreeRate))

	return alpha * 100 // Convert to percentage
}

func (a *PortfolioAnalytics) determineRiskLevel(annualizedVolatility float64) string {
	volatility := annualizedVolatility * 100

	if volatility < 10 {
		return "Low"
	} else if volatility < 25 {
		return "Medium"
	}
	return "High"
}

// calculateSMA calculates Simple Moving Average
func (a *PortfolioAnalytics) calculateSMA(prices []float64, period int) float64 {
	if len(prices) < period {
		return 0
	}

	var sum float64
	for i := len(prices) - period; i < len(prices); i++ {
		sum += prices[i]
	}

	return sum / float64(period)
}

// calculateRSI calculates Relative Strength Index
func (a *PortfolioAnalytics) calculateRSI(prices []float64, period int) float64 {
	if len(prices) < period+1 {
		return 0
	}

	gains := 0.0
	losses := 0.0

	// Calculate initial average gain and loss
	for i := 1; i <= period; i++ {
		change := prices[i] - prices[i-1]
		if change > 0 {
			gains += change
		} else {
			losses -= change
		}
	}

	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)

	// Calculate subsequent values
	for i := period + 1; i < len(prices); i++ {
		change := prices[i] - prices[i-1]
		if change > 0 {
			avgGain = (avgGain*float64(period-1) + change) / float64(period)
			avgLoss = (avgLoss * float64(period-1) / float64(period))
		} else {
			avgLoss = (avgLoss*float64(period-1) - change) / float64(period)
			avgGain = (avgGain * float64(period-1) / float64(period))
		}

		if avgLoss == 0 {
			return 100
		}
	}

	if avgLoss == 0 {
		return 100
	}

	rs := avgGain / avgLoss
	rsi := 100 - (100 / (1 + rs))

	return rsi
}

// calculateMACD calculates MACD line
func (a *PortfolioAnalytics) calculateMACD(prices []float64) float64 {
	if len(prices) < 26 {
		return 0
	}

	// Calculate EMA(12) and EMA(26)
	ema12 := a.calculateEMA(prices, 12)
	ema26 := a.calculateEMA(prices, 26)

	return ema12 - ema26
}

// calculateEMA calculates Exponential Moving Average
func (a *PortfolioAnalytics) calculateEMA(prices []float64, period int) float64 {
	if len(prices) == 0 {
		return 0
	}

	if len(prices) < period {
		// Use SMA if not enough data
		return a.calculateSMA(prices, len(prices))
	}

	// Calculate multiplier
	multiplier := 2.0 / float64(period+1)

	// Use SMA as first value
	sum := 0.0
	for i := 0; i < period; i++ {
		sum += prices[i]
	}
	ema := sum / float64(period)

	// Calculate EMA for remaining days
	for i := period; i < len(prices); i++ {
		ema = (prices[i]-ema)*multiplier + ema
	}

	return ema
}
