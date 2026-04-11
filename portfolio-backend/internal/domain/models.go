package domain

import (
	"context"
	"time"
)

type AssetType string

const (
	AssetTypeStock  AssetType = "STOCK"
	AssetTypeBond   AssetType = "BOND"
	AssetTypeCrypto AssetType = "CRYPTO"
)

type Asset struct {
	ID              string
	Ticker          string
	Name            string
	Type            AssetType
	Quantity        float64
	AveragePrice    float64
	MarketPrice     float64
	Currency        string
	Sector          string
	Industry        string
	BondCouponValue *float64
	LastSyncAt      *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Description     *string
	ISIN            *string
	FaceValue       *float64
	MaturityDate    *string
	IssueDate       *string
	Rating          *string
	ShortName       string
}

type TickerInfo struct {
	SecID          string
	ShortName      string
	RegNumber      string
	Name           string
	ISIN           string
	IsTraded       bool
	EmitentTitle   string
	Type           string
	Group          string
	PrimaryBoardID string
}

type Portfolio struct {
	ID              string
	Assets          []Asset
	TotalBalance    float64
	TotalCostBasis  float64
	TotalPnL        float64
	TotalPnLPercent float64
	LastSyncAt      *time.Time
	AssetCount      int
}

type CryptoClient interface {
	FetchPrice(ctx context.Context, symbol string) (float64, error)
}

type FiatClient interface {
	FetchPrice(ctx context.Context, ticker string, assetType AssetType) (float64, error)
}

type SecuritiesFetcher interface {
	FetchSecurities(ctx context.Context, query string) ([]Asset, error)
}

type AssetRepository interface {
	FindAll(ctx context.Context) ([]Asset, error)
	FindByTicker(ctx context.Context, ticker string) (*Asset, error)
	Upsert(ctx context.Context, asset *Asset) error
	Delete(ctx context.Context, id string) error
}

type UseCase interface {
	Execute(ctx context.Context) (interface{}, error)
}

type GetPortfolioUseCase interface {
	Execute(ctx context.Context) (*Portfolio, error)
}

type SyncAssetsUseCase interface {
	Execute(ctx context.Context) (int, []error)
}

type CreateAssetUseCase interface {
	Execute(ctx context.Context, ticker, name string, typ AssetType, quantity, averagePrice float64) (*Asset, error)
}

type UpdateAssetUseCase interface {
	Execute(ctx context.Context, id string, updates map[string]interface{}) (*Asset, error)
}

type DeleteAssetUseCase interface {
	Execute(ctx context.Context, id string) error
}

type Dividend struct {
	RegistryCloseDate string  `json:"registryclosedate"`
	Value             float64 `json:"value"`
	CurrencyID        string  `json:"currencyid"`
}

type GetDividendsUseCase interface {
	Execute(ctx context.Context, ticker string) (*DividendsResponse, error)
}

type DividendsClient interface {
	GetDividends(ctx context.Context, ticker string) (*DividendsResponse, error)
}

type DividendsResponse struct {
	Ticker    string     `json:"ticker"`
	Dividends []Dividend `json:"dividends"`
}

type CouponPayment struct {
	RegistryCloseDate string  `json:"registryclosedate"`
	PaymentDate       string  `json:"paymentdate"`
	CouponValue       float64 `json:"couponvalue"`
	FaceValue         float64 `json:"facevalue"`
}

type AmortizationPayment struct {
	RegistryCloseDate string  `json:"registryclosedate"`
	PaymentDate       string  `json:"paymentdate"`
	PaymentValue      float64 `json:"paymentvalue"`
	FaceValue         float64 `json:"facevalue"`
}

type BondPaymentsResponse struct {
	CouponPayments       []CouponPayment       `json:"couponpayments"`
	AmortizationPayments []AmortizationPayment `json:"amortizationpayments"`
}

type GetBondPaymentsUseCase interface {
	Execute(ctx context.Context, ticker string, from, till string) (*BondPaymentsResponse, error)
}

type BondPaymentsClient interface {
	GetBondPayments(ticker string, from, till string) (*BondPaymentsResponse, error)
}

// RiskMetrics represents portfolio risk analysis
type RiskMetrics struct {
	StandardDeviation   float64 `json:"standard_deviation"`
	EstimatedVolatility float64 `json:"estimated_volatility"`
	RiskLevel           string  `json:"risk_level"`
	MaximumDrawdown     float64 `json:"maximum_drawdown"`
	SharpeRatio         float64 `json:"sharpe_ratio"`
	Beta                float64 `json:"beta"`
	Alpha               float64 `json:"alpha"`
	SortinoRatio        float64 `json:"sortino_ratio"`
}

// SectorMetrics represents sector allocation analysis
type SectorMetrics struct {
	Sectors         []SectorAllocation `json:"sectors"`
	TopSector       string             `json:"top_sector"`
	TopSectorWeight float64            `json:"top_sector_weight"`
}

type SectorAllocation struct {
	Sector     string  `json:"sector"`
	Weight     float64 `json:"weight"`
	Value      float64 `json:"value"`
	AssetCount int     `json:"asset_count"`
}

// DividendMetrics represents dividend income analysis
type DividendMetrics struct {
	AnnualDividendYield  float64      `json:"annual_dividend_yield"`
	AnnualDividendIncome float64      `json:"annual_dividend_income"`
	ExDividends          []ExDividend `json:"upcoming_dividends"`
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
	SMA20  float64 `json:"sma20"`
	SMA50  float64 `json:"sma50"`
	SMA200 float64 `json:"sma200"`
	RSI14  float64 `json:"rsi14"`
	MACD   float64 `json:"macd"`
}

// PortfolioAnalyticsService interface
type PortfolioAnalyticsService interface {
	CalculateRiskMetrics(ctx context.Context, portfolio *Portfolio) (*RiskMetrics, error)
	CalculateSectorMetrics(portfolio *Portfolio) *SectorMetrics
	CalculateDividendMetrics(ctx context.Context, portfolio *Portfolio, client DividendsClient) (*DividendMetrics, error)
	CalculateTrendMetrics(ctx context.Context, portfolio *Portfolio) (*TrendMetrics, error)
}
