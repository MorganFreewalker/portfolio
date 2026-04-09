package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"portfolio-backend/internal/domain"
)

type Asset struct {
	ID              string  `gorm:"type:uuid;primaryKey"`
	Ticker          string  `gorm:"type:varchar(255);uniqueIndex"`
	Name            string  `gorm:"type:varchar(255)"`
	Type            string  `gorm:"type:varchar(50)"`
	Quantity        float64 `gorm:"type:real;default:0"`
	AveragePrice    float64 `gorm:"type:real;default:0"`
	MarketPrice     float64 `gorm:"type:real;default:0"`
	Currency        string  `gorm:"type:varchar(10);default:'Unknown'"`
	Sector          string  `gorm:"type:varchar(100);default:'Other'"`
	Industry        string  `gorm:"type:varchar(100);default:'Other'"`
	Description     *string
	ISIN            *string
	FaceValue       *float64
	MaturityDate    *string
	IssueDate       *string
	Rating          *string
	ShortName       string
	BondCouponValue *float64
	LastSyncAt      *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (a *Asset) ToDomain() *domain.Asset {
	return &domain.Asset{
		ID:              a.ID,
		Ticker:          a.Ticker,
		Name:            a.Name,
		Type:            domain.AssetType(a.Type),
		Quantity:        a.Quantity,
		AveragePrice:    a.AveragePrice,
		MarketPrice:     a.MarketPrice,
		Currency:        a.Currency,
		Sector:          a.Sector,
		Industry:        a.Industry,
		Description:     a.Description,
		ISIN:            a.ISIN,
		FaceValue:       a.FaceValue,
		MaturityDate:    a.MaturityDate,
		IssueDate:       a.IssueDate,
		Rating:          a.Rating,
		ShortName:       a.ShortName,
		BondCouponValue: a.BondCouponValue,
		LastSyncAt:      a.LastSyncAt,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
	}
}

func FromDomain(asset *domain.Asset) *Asset {
	var BondCouponValue *float64
	if asset.BondCouponValue != nil {
		BondCouponValue = asset.BondCouponValue
	}

	return &Asset{
		ID:              asset.ID,
		Ticker:          asset.Ticker,
		Name:            asset.Name,
		Type:            string(asset.Type),
		Quantity:        asset.Quantity,
		AveragePrice:    asset.AveragePrice,
		MarketPrice:     asset.MarketPrice,
		Currency:        asset.Currency,
		Sector:          asset.Sector,
		Industry:        asset.Industry,
		Description:     asset.Description,
		ISIN:            asset.ISIN,
		FaceValue:       asset.FaceValue,
		MaturityDate:    asset.MaturityDate,
		IssueDate:       asset.IssueDate,
		Rating:          asset.Rating,
		ShortName:       asset.ShortName,
		BondCouponValue: BondCouponValue,
		LastSyncAt:      asset.LastSyncAt,
		CreatedAt:       asset.CreatedAt,
		UpdatedAt:       asset.UpdatedAt,
	}
}

type sqliteDB struct {
	db *gorm.DB
}

func NewSQLiteDB(db *gorm.DB) *sqliteDB {
	return &sqliteDB{db: db}
}

func (s *sqliteDB) FindAll(ctx context.Context) ([]domain.Asset, error) {
	var assets []Asset
	if err := s.db.WithContext(ctx).Find(&assets).Error; err != nil {
		return nil, err
	}

	result := make([]domain.Asset, len(assets))
	for i, a := range assets {
		result[i] = *a.ToDomain()
	}
	return result, nil
}

func (s *sqliteDB) FindByTicker(ctx context.Context, ticker string) (*domain.Asset, error) {
	var asset Asset
	if err := s.db.WithContext(ctx).Where("ticker = ?", ticker).First(&asset).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return asset.ToDomain(), nil
}

func (s *sqliteDB) Upsert(ctx context.Context, asset *domain.Asset) error {
	dbAsset := FromDomain(asset)

	// Generate UUID if not set
	if dbAsset.ID == "" {
		dbAsset.ID = generateUUID()
	}

	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "ticker"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "quantity", "average_price", "market_price", "currency", "sector", "bond_coupon_value", "last_sync_at", "updated_at"}),
	}).Create(dbAsset).Error
}

func generateUUID() string {
	return uuid.New().String()
}

func (s *sqliteDB) Delete(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&Asset{}, "id = ?", id).Error
}
