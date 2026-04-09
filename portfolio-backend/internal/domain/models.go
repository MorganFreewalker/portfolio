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
