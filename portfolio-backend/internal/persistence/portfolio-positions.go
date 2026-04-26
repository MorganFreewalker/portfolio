package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"portfolio-backend/internal/domain"
)

type MOEXPosition struct {
	ID           string  `gorm:"type:uuid;primaryKey"`
	Ticker       string  `gorm:"type:varchar(255);uniqueIndex"`
	Type         string  `gorm:"type:varchar(50)"`
	Quantity     float64 `gorm:"type:real;default:0"`
	AveragePrice float64 `gorm:"type:real;default:0"`
	MarketPrice  float64 `gorm:"type:real;default:0"`
	MarketInfoID string  `gorm:"type:varchar(36)"`
	PortfolioID  string  `gorm:"type:varchar(36)"`
	LastSyncAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (p *MOEXPosition) ToDomain() *domain.Asset {
	return &domain.Asset{
		ID:           p.ID,
		Ticker:       p.Ticker,
		Type:         domain.AssetType(p.Type),
		Quantity:     p.Quantity,
		AveragePrice: p.AveragePrice,
		MarketPrice:  p.MarketPrice,
		PortfolioID:  p.PortfolioID,
		MarketInfoID: p.MarketInfoID,
		LastSyncAt:   p.LastSyncAt,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}

func FromMOEXPosition(asset *domain.Asset) *MOEXPosition {
	return &MOEXPosition{
		ID:           asset.ID,
		Ticker:       asset.Ticker,
		Type:         string(asset.Type),
		Quantity:     asset.Quantity,
		AveragePrice: asset.AveragePrice,
		MarketPrice:  asset.MarketPrice,
		PortfolioID:  asset.PortfolioID,
		MarketInfoID: asset.MarketInfoID,
		LastSyncAt:   asset.LastSyncAt,
		CreatedAt:    asset.CreatedAt,
		UpdatedAt:    asset.UpdatedAt,
	}
}

type BinancePosition struct {
	ID           string  `gorm:"type:uuid;primaryKey"`
	Ticker       string  `gorm:"type:varchar(255);uniqueIndex"`
	Quantity     float64 `gorm:"type:real;default:0"`
	AveragePrice float64 `gorm:"type:real;default:0"`
	MarketPrice  float64 `gorm:"type:real;default:0"`
	MarketInfoID string  `gorm:"type:varchar(36)"`
	PortfolioID  string  `gorm:"type:varchar(36)"`
	LastSyncAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (p *BinancePosition) ToDomain() *domain.Asset {
	return &domain.Asset{
		ID:           p.ID,
		Ticker:       p.Ticker,
		Quantity:     p.Quantity,
		AveragePrice: p.AveragePrice,
		MarketPrice:  p.MarketPrice,
		PortfolioID:  p.PortfolioID,
		MarketInfoID: p.MarketInfoID,
		LastSyncAt:   p.LastSyncAt,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}

func FromBinancePosition(asset *domain.Asset) *BinancePosition {
	return &BinancePosition{
		ID:           asset.ID,
		Ticker:       asset.Ticker,
		Quantity:     asset.Quantity,
		AveragePrice: asset.AveragePrice,
		MarketPrice:  asset.MarketPrice,
		PortfolioID:  asset.PortfolioID,
		MarketInfoID: asset.MarketInfoID,
		LastSyncAt:   asset.LastSyncAt,
		CreatedAt:    asset.CreatedAt,
		UpdatedAt:    asset.UpdatedAt,
	}
}

type moexPortfolioRepository struct {
	db *gorm.DB
}

func NewMoexPortfolioRepository(db *gorm.DB) domain.MOEXAssetRepository {
	return &moexPortfolioRepository{db: db}
}

func (r *moexPortfolioRepository) FindByTicker(ctx context.Context, ticker string) (*domain.Asset, error) {
	var pos MOEXPosition
	if err := r.db.WithContext(ctx).Where("ticker = ?", ticker).First(&pos).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return pos.ToDomain(), nil
}

func (r *moexPortfolioRepository) FindAll(ctx context.Context) ([]domain.Asset, error) {
	var positions []MOEXPosition
	if err := r.db.WithContext(ctx).Find(&positions).Error; err != nil {
		return nil, err
	}

	result := make([]domain.Asset, 0, len(positions))
	for _, p := range positions {
		result = append(result, *p.ToDomain())
	}
	return result, nil
}

func (r *moexPortfolioRepository) Upsert(ctx context.Context, asset *domain.Asset) error {
	dbPos := FromMOEXPosition(asset)

	if dbPos.ID == "" {
		dbPos.ID = uuid.New().String()
		dbPos.CreatedAt = time.Now()
	}
	dbPos.UpdatedAt = time.Now()

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "ticker"}},
		DoUpdates: clause.AssignmentColumns([]string{"quantity", "average_price", "market_price", "market_info_id", "portfolio_id", "updated_at", "last_sync_at"}),
	}).Create(dbPos).Error
}

func (r *moexPortfolioRepository) Delete(ctx context.Context, ticker string) error {
	return r.db.WithContext(ctx).Where("ticker = ?", ticker).Delete(&MOEXPosition{}).Error
}

func (r *moexPortfolioRepository) FindBySymbol(ctx context.Context, symbol string) (*domain.Asset, error) {
	return r.FindByTicker(ctx, symbol)
}

type binancePortfolioRepository struct {
	db *gorm.DB
}

func NewBinancePortfolioRepository(db *gorm.DB) domain.BinanceAssetRepository {
	return &binancePortfolioRepository{db: db}
}

func (r *binancePortfolioRepository) FindBySymbol(ctx context.Context, symbol string) (*domain.Asset, error) {
	var pos BinancePosition
	if err := r.db.WithContext(ctx).Where("ticker = ?", symbol).First(&pos).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return pos.ToDomain(), nil
}

func (r *binancePortfolioRepository) FindAll(ctx context.Context) ([]domain.Asset, error) {
	var positions []BinancePosition
	if err := r.db.WithContext(ctx).Find(&positions).Error; err != nil {
		return nil, err
	}

	result := make([]domain.Asset, 0, len(positions))
	for _, p := range positions {
		result = append(result, *p.ToDomain())
	}
	return result, nil
}

func (r *binancePortfolioRepository) Upsert(ctx context.Context, asset *domain.Asset) error {
	dbPos := FromBinancePosition(asset)

	if dbPos.ID == "" {
		dbPos.ID = uuid.New().String()
		dbPos.CreatedAt = time.Now()
	}
	dbPos.UpdatedAt = time.Now()

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "ticker"}},
		DoUpdates: clause.AssignmentColumns([]string{"quantity", "average_price", "market_price", "market_info_id", "portfolio_id", "updated_at", "last_sync_at"}),
	}).Create(dbPos).Error
}

func (r *binancePortfolioRepository) Delete(ctx context.Context, symbol string) error {
	return r.db.WithContext(ctx).Where("ticker = ?", symbol).Delete(&BinancePosition{}).Error
}
