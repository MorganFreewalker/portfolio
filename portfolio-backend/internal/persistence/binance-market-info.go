package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"portfolio-backend/internal/domain"
)

type BinanceMarketInfo struct {
	ID         string  `gorm:"type:uuid;primaryKey"`
	Symbol     string  `gorm:"type:varchar(255);uniqueIndex"`
	Name       string  `gorm:"type:varchar(255)"`
	Price      float64 `gorm:"type:real"`
	Volume     float64 `gorm:"type:real"`
	QuoteAsset string  `gorm:"type:varchar(50)"`
	BaseAsset  string  `gorm:"type:varchar(50)"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (b *BinanceMarketInfo) ToDomain() *domain.BinanceMarketInfo {
	return &domain.BinanceMarketInfo{
		ID:         b.ID,
		Symbol:     b.Symbol,
		Name:       b.Name,
		Price:      b.Price,
		Volume:     b.Volume,
		QuoteAsset: b.QuoteAsset,
		BaseAsset:  b.BaseAsset,
		CreatedAt:  b.CreatedAt,
		UpdatedAt:  b.UpdatedAt,
	}
}

func FromBinanceMarketInfo(info *domain.BinanceMarketInfo) *BinanceMarketInfo {
	return &BinanceMarketInfo{
		ID:         info.ID,
		Symbol:     info.Symbol,
		Name:       info.Name,
		Price:      info.Price,
		Volume:     info.Volume,
		QuoteAsset: info.QuoteAsset,
		BaseAsset:  info.BaseAsset,
		CreatedAt:  info.CreatedAt,
		UpdatedAt:  info.UpdatedAt,
	}
}

type binanceMarketInfoRepository struct {
	db *gorm.DB
}

func NewBinanceMarketInfoRepository(db *gorm.DB) domain.BinanceMarketInfoRepository {
	return &binanceMarketInfoRepository{db: db}
}

func (r *binanceMarketInfoRepository) FindBySymbol(ctx context.Context, symbol string) (*domain.BinanceMarketInfo, error) {
	var info BinanceMarketInfo
	if err := r.db.WithContext(ctx).Where("symbol = ?", symbol).First(&info).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return info.ToDomain(), nil
}

func (r *binanceMarketInfoRepository) FindAll(ctx context.Context) ([]domain.BinanceMarketInfo, error) {
	var infos []BinanceMarketInfo
	if err := r.db.WithContext(ctx).Find(&infos).Error; err != nil {
		return nil, err
	}

	result := make([]domain.BinanceMarketInfo, len(infos))
	for _, b := range infos {
		result = append(result, *b.ToDomain())
	}
	return result, nil
}

func (r *binanceMarketInfoRepository) Upsert(ctx context.Context, info *domain.BinanceMarketInfo) error {
	dbInfo := FromBinanceMarketInfo(info)

	if dbInfo.ID == "" {
		dbInfo.ID = uuid.New().String()
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "symbol"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "price", "volume", "quote_asset", "base_asset", "updated_at"}),
	}).Create(dbInfo).Error
}
