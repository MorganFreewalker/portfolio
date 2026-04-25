package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"portfolio-backend/internal/domain"
)

type MOEXMarketInfo struct {
	ID           string `gorm:"type:uuid;primaryKey"`
	Ticker       string `gorm:"type:varchar(255);uniqueIndex"`
	Name         string `gorm:"type:varchar(255)"`
	Type         string `gorm:"type:varchar(50)"`
	Currency     string `gorm:"type:varchar(10);default:'RUB'"`
	Sector       string `gorm:"type:varchar(100);default:'Other'"`
	Description  *string
	ISIN         *string
	FaceValue    *float64
	MaturityDate *string
	Rating       *string
	ShortName    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (m *MOEXMarketInfo) ToDomain() *domain.MOEXMarketInfo {
	return &domain.MOEXMarketInfo{
		ID:           m.ID,
		Ticker:       m.Ticker,
		Name:         m.Name,
		Type:         domain.AssetType(m.Type),
		Currency:     m.Currency,
		Sector:       m.Sector,
		Description:  m.Description,
		ISIN:         m.ISIN,
		FaceValue:    m.FaceValue,
		MaturityDate: m.MaturityDate,
		Rating:       m.Rating,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func FromMoexMarketInfo(info *domain.MOEXMarketInfo) *MOEXMarketInfo {
	return &MOEXMarketInfo{
		ID:           info.ID,
		Ticker:       info.Ticker,
		Name:         info.Name,
		Type:         string(info.Type),
		Currency:     info.Currency,
		Sector:       info.Sector,
		Description:  info.Description,
		ISIN:         info.ISIN,
		FaceValue:    info.FaceValue,
		MaturityDate: info.MaturityDate,
		Rating:       info.Rating,
		ShortName:    info.Ticker,
		CreatedAt:    info.CreatedAt,
		UpdatedAt:    info.UpdatedAt,
	}
}

type moexMarketInfoRepository struct {
	db *gorm.DB
}

func NewMoexMarketInfoRepository(db *gorm.DB) domain.MOEXMarketInfoRepository {
	return &moexMarketInfoRepository{db: db}
}

func (r *moexMarketInfoRepository) FindByTicker(ctx context.Context, ticker string) (*domain.MOEXMarketInfo, error) {
	var info MOEXMarketInfo
	if err := r.db.WithContext(ctx).Where("ticker = ?", ticker).First(&info).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return info.ToDomain(), nil
}

func (r *moexMarketInfoRepository) FindAll(ctx context.Context) ([]domain.MOEXMarketInfo, error) {
	var infos []MOEXMarketInfo
	if err := r.db.WithContext(ctx).Find(&infos).Error; err != nil {
		return nil, err
	}

	result := make([]domain.MOEXMarketInfo, len(infos))
	for _, m := range infos {
		result = append(result, *m.ToDomain())
	}
	return result, nil
}

func (r *moexMarketInfoRepository) Upsert(ctx context.Context, info *domain.MOEXMarketInfo) error {
	dbInfo := FromMoexMarketInfo(info)

	if dbInfo.ID == "" {
		dbInfo.ID = uuid.New().String()
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "ticker"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "currency", "sector", "description", "isin", "face_value", "maturity_date", "rating", "updated_at"}),
	}).Create(dbInfo).Error
}
