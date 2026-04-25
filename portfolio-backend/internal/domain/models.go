package domain

import (
	"context"
	"time"
)

type AssetType string

const (
	AssetTypeStock      AssetType = "STOCK"
	AssetTypeBond       AssetType = "BOND"
	AssetTypeCrypto     AssetType = "CRYPTO"
	AssetTypeRealEstate AssetType = "REAL_ESTATE"
	AssetTypeVehicle    AssetType = "VEHICLE"
)

type PortfolioAssets struct {
	MOEX    []Asset `json:"moex"`
	Binance []Asset `json:"binance"`
}

func (pa *PortfolioAssets) GetAllAssets() []Asset {
	all := make([]Asset, 0, len(pa.MOEX)+len(pa.Binance))
	all = append(all, pa.MOEX...)
	all = append(all, pa.Binance...)
	return all
}

type Asset struct {
	ID              string     `json:"id"`
	Ticker          string     `json:"ticker"`
	Name            string     `json:"name"`
	Type            AssetType  `json:"type"`
	Quantity        float64    `json:"quantity"`
	AveragePrice    float64    `json:"averagePrice"`
	MarketPrice     float64    `json:"marketPrice"`
	Currency        string     `json:"currency"`
	Sector          string     `json:"sector"`
	ShortName       string     `json:"shortName"`
	Description     *string    `json:"description,omitempty"`
	ISIN            *string    `json:"isin,omitempty"`
	MarketInfoID    string     `json:"marketInfoId"`
	PortfolioID     string     `json:"portfolioId"`
	Industry        string     `json:"industry"`
	FaceValue       *float64   `json:"faceValue,omitempty"`
	MaturityDate    *string    `json:"maturityDate,omitempty"`
	IssueDate       *string    `json:"issueDate,omitempty"`
	Rating          *string    `json:"rating,omitempty"`
	BondCouponValue *float64   `json:"bondCouponValue,omitempty"`
	LastSyncAt      *time.Time `json:"lastSyncAt,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

type RealEstateAsset struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Type         string    `json:"type"`
	Location     string    `json:"location"`
	Area         float64   `json:"area"`
	PricePerUnit float64   `json:"pricePerUnit"`
	Quantity     int       `json:"quantity"`
	TotalValue   float64   `json:"totalValue"`
	Currency     string    `json:"currency"`
	PortfolioID  string    `json:"portfolioId"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type VehicleAsset struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Brand       string    `json:"brand"`
	Model       string    `json:"model"`
	Year        int       `json:"year"`
	VIN         string    `json:"vin,omitempty"`
	Price       float64   `json:"price"`
	Currency    string    `json:"currency"`
	PortfolioID string    `json:"portfolioId"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type MOEXMarketInfo struct {
	ID           string    `json:"id"`
	Ticker       string    `json:"ticker"`
	Name         string    `json:"name"`
	Type         AssetType `json:"type"`
	Currency     string    `json:"currency"`
	Sector       string    `json:"sector"`
	Description  *string   `json:"description,omitempty"`
	ISIN         *string   `json:"isin,omitempty"`
	FaceValue    *float64  `json:"face_value,omitempty"`
	MaturityDate *string   `json:"maturity_date,omitempty"`
	Rating       *string   `json:"rating,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type BinanceMarketInfo struct {
	ID         string    `json:"id"`
	Symbol     string    `json:"symbol"`
	Name       string    `json:"name"`
	Price      float64   `json:"price"`
	Volume     float64   `json:"volume"`
	QuoteAsset string    `json:"quote_asset"`
	BaseAsset  string    `json:"base_asset"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type BondPaymentsResponse struct {
	CouponPayments       []CouponPayment       `json:"coupon_payments"`
	AmortizationPayments []AmortizationPayment `json:"amortization_payments"`
}

type CouponPayment struct {
	RegistryCloseDate string  `json:"registry_close_date"`
	PaymentDate       string  `json:"payment_date"`
	CouponValue       float64 `json:"coupon_value"`
	FaceValue         float64 `json:"face_value"`
}

type AmortizationPayment struct {
	RegistryCloseDate string  `json:"registry_close_date"`
	PaymentDate       string  `json:"payment_date"`
	PaymentValue      float64 `json:"payment_value"`
	FaceValue         float64 `json:"face_value"`
}

type Portfolio struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Assets          PortfolioAssets `json:"assets"`
	TotalBalance    float64         `json:"total_balance"`
	TotalCostBasis  float64         `json:"total_cost_basis"`
	TotalPnL        float64         `json:"total_pnl"`
	TotalPnLPercent float64         `json:"total_pnl_percent"`
	LastSyncAt      *time.Time      `json:"last_sync_at"`
	AssetCount      int             `json:"asset_count"`
}

type Dividend struct {
	RegistryCloseDate string  `json:"registry_close_date"`
	Value             float64 `json:"value"`
	CurrencyID        string  `json:"currency_id"`
}

type DividendsResponse struct {
	Ticker    string     `json:"ticker"`
	Dividends []Dividend `json:"dividends"`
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

type MOEXAssetRepository interface {
	FindByTicker(ctx context.Context, ticker string) (*Asset, error)
	FindAll(ctx context.Context) ([]Asset, error)
	Upsert(ctx context.Context, asset *Asset) error
	Delete(ctx context.Context, ticker string) error
}

type AssetRepository interface {
	FindByTicker(ctx context.Context, ticker string) (*Asset, error)
	FindAll(ctx context.Context) ([]Asset, error)
	Upsert(ctx context.Context, asset *Asset) error
	Delete(ctx context.Context, ticker string) error
}

type BinanceAssetRepository interface {
	FindBySymbol(ctx context.Context, symbol string) (*Asset, error)
	FindAll(ctx context.Context) ([]Asset, error)
	Upsert(ctx context.Context, asset *Asset) error
	Delete(ctx context.Context, symbol string) error
}

type RealEstateAssetRepository interface {
	FindAll(ctx context.Context, portfolioID string) ([]RealEstateAsset, error)
	Save(ctx context.Context, asset *RealEstateAsset) error
	Delete(ctx context.Context, id string) error
}

type VehicleAssetRepository interface {
	FindAll(ctx context.Context, portfolioID string) ([]VehicleAsset, error)
	Save(ctx context.Context, asset *VehicleAsset) error
	Delete(ctx context.Context, id string) error
}

type MOEXMarketInfoRepository interface {
	FindByTicker(ctx context.Context, ticker string) (*MOEXMarketInfo, error)
	FindAll(ctx context.Context) ([]MOEXMarketInfo, error)
	Upsert(ctx context.Context, info *MOEXMarketInfo) error
}

type BinanceMarketInfoRepository interface {
	FindBySymbol(ctx context.Context, symbol string) (*BinanceMarketInfo, error)
	FindAll(ctx context.Context) ([]BinanceMarketInfo, error)
	Upsert(ctx context.Context, info *BinanceMarketInfo) error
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
	Execute(ctx context.Context, ticker string) error
}

// TickerInfo represents security information from MOEX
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

// DividendsClient interface for fetching dividend data
type DividendsClient interface {
	GetDividends(ctx context.Context, ticker string) (*DividendsResponse, error)
}

// BondPaymentsClient interface for fetching bond payment data
type BondPaymentsClient interface {
	GetBondPayments(ticker, from, till string) (*BondPaymentsResponse, error)
}
