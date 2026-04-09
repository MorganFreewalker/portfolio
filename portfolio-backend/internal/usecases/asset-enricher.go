package usecases

import (
	"strings"

	"portfolio-backend/internal/domain"
)

var sectorMap = map[string]string{
	"SBER":  "Finance",
	"SBERP": "Finance",
	"GAZP":  "Energy",
	"LKOH":  "Energy",
	"NVTK":  "Energy",
	"MGNT":  "Consumer Discretionary",
	"ROSN":  "Energy",
	"TRNF":  "Industrials",
	"TRNFP": "Industrials",
	"MTSS":  "Telecommunications",
	"ALRS":  "Basic Materials",
	"GMKN":  "Basic Materials",
	"NLMK":  "Basic Materials",
	"PLZL":  "Consumer Discretionary",
	"MOEX":  "Finance",
	"MAGN":  "Basic Materials",
	"FEES":  "Industrials",
	"FIVE":  "Consumer Discretionary",
	"PIK":   "Consumer Discretionary",
	"RTKM":  "Consumer Discretionary",
	"RUAL":  "Basic Materials",
	"SNGS":  "Energy",
	"SNGSP": "Energy",
	"TATN":  "Telecommunications",
	"TATNP": "Telecommunications",
	"YNDX":  "Information Technology",
	"POLY":  "Consumer Discretionary",
	"MSTT":  "Finance",
	"MSTTP": "Finance",
	"RASP":  "Industrials",
	"RPRI":  "Industrials",
	"SPBF":  "Finance",
	"SPBFS": "Finance",
	"CBOM":  "Finance",
	"IRAO":  "Consumer Staples",
	"AKRN":  "Consumer Staples",
	"NOTK":  "Consumer Staples",
	"PHOR":  "Basic Materials",
	"GME":   "Basic Materials",
	"LSRG":  "Basic Materials",
	"CHGZ":  "Basic Materials",
	"RUALP": "Basic Materials",
	"BANE":  "Basic Materials",
	"ROST":  "Consumer Discretionary",
	"CHMF":  "Basic Materials",
	"SWPH":  "Healthcare",
	"SMLT":  "Basic Materials",
	"PIKK":  "Consumer Discretionary",
	"OZON":  "Consumer Discretionary",
	"TCSG":  "Information Technology",
	"VKCO":  "Information Technology",
	"ALTN":  "Healthcare",
	"ENRU":  "Energy",
	"MVID":  "Consumer Discretionary",
	"KROT":  "Consumer Discretionary",
}

var currencyMap = map[string]string{
	"SBER": "RUB", "SBERP": "RUB", "GAZP": "RUB", "LKOH": "RUB", "NVTK": "RUB",
	"MGNT": "RUB", "ROSN": "RUB", "TRNF": "RUB", "TRNFP": "RUB", "MTSS": "RUB",
	"ALRS": "RUB", "GMKN": "RUB", "NLMK": "RUB", "PLZL": "RUB", "MOEX": "RUB",
	"MAGN": "RUB", "FEES": "RUB", "FIVE": "RUB", "PIK": "RUB", "RTKM": "RUB",
	"RUAL": "RUB", "SNGS": "RUB", "SNGSP": "RUB", "TATN": "RUB", "TATNP": "RUB",
	"YNDX": "RUB", "POLY": "RUB", "MSTT": "RUB", "MSTTP": "RUB", "RASP": "RUB",
	"RPRI": "RUB", "SPBF": "RUB", "SPBFS": "RUB", "CBOM": "RUB", "IRAO": "RUB",
	"AKRN": "RUB", "NOTK": "RUB", "PHOR": "RUB", "GME": "RUB", "LSRG": "RUB",
	"CHGZ": "RUB", "RUALP": "RUB", "BANE": "RUB", "ROST": "RUB", "CHMF": "RUB",
	"SWPH": "RUB", "SMLT": "RUB", "PIKK": "RUB", "OZON": "RUB", "TCSG": "RUB",
	"VKCO": "RUB", "ALTN": "RUB", "ENRU": "RUB", "MVID": "RUB", "KROT": "RUB",
}

// AssetEnricherService enriches assets with sector and currency data
type AssetEnricherService struct{}

// NewAssetEnricherService creates a new AssetEnricherService
func NewAssetEnricherService() *AssetEnricherService {
	return &AssetEnricherService{}
}

// EnrichAsset adds sector and currency information to an asset based on its ticker
// This service encapsulates the business logic for ticker analysis
func (s *AssetEnricherService) EnrichAsset(asset *domain.Asset) *domain.Asset {
	ticker := strings.ToUpper(asset.Ticker)
	asset.Sector = s.getSectorForTicker(ticker)
	asset.Currency = s.getCurrencyForTicker(ticker)
	return asset
}

// EnrichAssets adds sector and currency information to all assets
func (s *AssetEnricherService) EnrichAssets(assets []domain.Asset) []domain.Asset {
	for i := range assets {
		s.EnrichAsset(&assets[i])
	}
	return assets
}

// EnrichPortfolio adds sector and currency information to all assets in a portfolio
func (s *AssetEnricherService) EnrichPortfolio(portfolio *domain.Portfolio) *domain.Portfolio {
	portfolio.Assets = s.EnrichAssets(portfolio.Assets)
	return portfolio
}

func (s *AssetEnricherService) getSectorForTicker(ticker string) string {
	sector, found := sectorMap[strings.ToUpper(ticker)]
	if found {
		return sector
	}
	return "Other"
}

func (s *AssetEnricherService) getCurrencyForTicker(ticker string) string {
	currency, found := currencyMap[strings.ToUpper(ticker)]
	if found {
		return currency
	}
	return "Unknown"
}

// GetSectorForTicker looks up sector for a given ticker
// This is the PUBLIC API - frontend should call this via backend
func (s *AssetEnricherService) GetSectorForTicker(ticker string) (string, error) {
	sector, found := sectorMap[strings.ToUpper(ticker)]
	if found {
		return sector, nil
	}
	return "Other", nil
}

// GetCurrencyForTicker looks up currency for a given ticker
// This is the PUBLIC API - frontend should call this via backend
func (s *AssetEnricherService) GetCurrencyForTicker(ticker string) (string, error) {
	currency, found := currencyMap[strings.ToUpper(ticker)]
	if found {
		return currency, nil
	}
	return "Unknown", nil
}
