package usecases

import (
	"context"
	"testing"

	"portfolio-backend/internal/domain"
)

type mockRepo struct {
	assets []domain.Asset
}

func (m *mockRepo) FindAll(ctx context.Context) ([]domain.Asset, error) {
	return m.assets, nil
}

func (m *mockRepo) FindByTicker(ctx context.Context, ticker string) (*domain.Asset, error) {
	for _, a := range m.assets {
		if a.Ticker == ticker {
			return &a, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) FindBySymbol(ctx context.Context, symbol string) (*domain.Asset, error) {
	return m.FindByTicker(ctx, symbol)
}

func (m *mockRepo) Upsert(ctx context.Context, asset *domain.Asset) error {
	m.assets = append(m.assets, *asset)
	return nil
}

func (m *mockRepo) Delete(ctx context.Context, ticker string) error {
	for i, a := range m.assets {
		if a.Ticker == ticker {
			m.assets = append(m.assets[:i], m.assets[i+1:]...)
			return nil
		}
	}
	return nil
}

type mockCryptoClient struct {
	price float64
	err   error
}

func (m *mockCryptoClient) FetchPrice(ctx context.Context, symbol string) (float64, error) {
	return m.price, m.err
}

type mockFiatClient struct {
	price float64
	err   error
}

func (m *mockFiatClient) FetchPrice(ctx context.Context, ticker string, assetType domain.AssetType) (float64, error) {
	return m.price, m.err
}

func TestGetPortfolioUseCase(t *testing.T) {
	moexRepo := &mockRepo{
		assets: []domain.Asset{
			{
				ID:              "1",
				Ticker:          "SBER",
				Name:            "Sberbank",
				Type:            domain.AssetTypeStock,
				Quantity:        100,
				AveragePrice:    250,
				MarketPrice:     0,
				BondCouponValue: nil,
			},
		},
	}
	binanceRepo := &mockRepo{}
	cryptoCli := &mockCryptoClient{price: 0}
	fiatCli := &mockFiatClient{price: 315.5}

	uc := NewGetPortfolioUseCase(moexRepo, binanceRepo, cryptoCli, fiatCli)

	portfolio, err := uc.Execute(context.Background())
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if portfolio.TotalBalance != 31550 {
		t.Errorf("Expected balance 31550, got %f", portfolio.TotalBalance)
	}
}

func TestSyncAssetsUseCase(t *testing.T) {
	// Setup mock repos with sample assets
	moexRepo := &mockRepo{
		assets: []domain.Asset{
			{ID: "1", Ticker: "SBER", Type: domain.AssetTypeStock, Quantity: 100, AveragePrice: 250},
			{ID: "2", Ticker: "GAZP", Type: domain.AssetTypeStock, Quantity: 50, AveragePrice: 180},
			{ID: "3", Ticker: "LKOH", Type: domain.AssetTypeStock, Quantity: 10, AveragePrice: 8500},
			{ID: "4", Ticker: "CBON", Type: domain.AssetTypeBond, Quantity: 1000, AveragePrice: 950},
			{ID: "5", Ticker: "SU26224", Type: domain.AssetTypeBond, Quantity: 10, AveragePrice: 1000},
		},
	}
	binanceRepo := &mockRepo{assets: []domain.Asset{}}
	cryptoCli := &mockCryptoClient{price: 50000}
	fiatCli := &mockFiatClient{price: 300}

	uc := NewSyncAssetsUseCase(moexRepo, binanceRepo, cryptoCli, fiatCli)

	synced, errors := uc.Execute(context.Background())

	if len(errors) != 0 {
		t.Errorf("Expected no errors, got %d", len(errors))
	}

	if synced != 5 {
		t.Errorf("Expected 5 synced assets, got %d", synced)
	}
}

func TestCreateAssetUseCase(t *testing.T) {
	moexRepo := &mockRepo{assets: []domain.Asset{}}

	uc := NewCreateAssetUseCase(moexRepo)

	asset, err := uc.Execute(context.Background(), "AAPL", "Apple Inc.", domain.AssetTypeStock, 50, 150)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if asset.Ticker != "AAPL" {
		t.Errorf("Expected ticker AAPL, got %s", asset.Ticker)
	}

	if len(moexRepo.assets) != 1 {
		t.Errorf("Expected 1 asset in repo, got %d", len(moexRepo.assets))
	}
}

func TestUpdateAssetUseCase(t *testing.T) {
	moexRepo := &mockRepo{
		assets: []domain.Asset{
			{
				ID:           "1",
				Ticker:       "SBER",
				Name:         "Sberbank",
				Type:         domain.AssetTypeStock,
				Quantity:     100,
				AveragePrice: 250,
				MarketPrice:  300,
			},
		},
	}

	uc := NewUpdateAssetUseCase(moexRepo)

	updates := map[string]interface{}{
		"quantity":     float64(200),
		"averagePrice": float64(240),
	}

	asset, err := uc.Execute(context.Background(), "SBER", updates)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if asset.Quantity != 200 {
		t.Errorf("Expected quantity 200, got %f", asset.Quantity)
	}
}

func TestDeleteAssetUseCase(t *testing.T) {
	moexRepo := &mockRepo{
		assets: []domain.Asset{
			{
				ID:           "1",
				Ticker:       "SBER",
				Name:         "Sberbank",
				Type:         domain.AssetTypeStock,
				Quantity:     100,
				AveragePrice: 250,
				MarketPrice:  300,
			},
		},
	}

	uc := NewDeleteAssetUseCase(moexRepo)

	err := uc.Execute(context.Background(), "SBER")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestGetSecuritiesInfoUseCase(t *testing.T) {
	fiatCli := &mockFiatClient{price: 300}
	uc := NewGetSecuritiesInfoUseCase(fiatCli)

	assets, err := uc.Execute(context.Background())
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(assets) > 0 {
		for _, asset := range assets {
			if asset.Sector == "" {
				t.Errorf("Expected sector to be set, got empty for ticker %s", asset.Ticker)
			}
			if asset.Currency == "" {
				t.Errorf("Expected currency to be set, got empty for ticker %s", asset.Ticker)
			}
		}
	}
}

type MockMOEXClient struct{}

func (m *MockMOEXClient) FetchPrice(ctx context.Context, ticker string, assetType domain.AssetType) (float64, error) {
	return 300, nil
}

func TestSyncAssetsUseCase_HTTP_Mock(t *testing.T) {
	moexRepo := &mockRepo{
		assets: []domain.Asset{
			{ID: "1", Ticker: "SBER", Type: domain.AssetTypeStock, Quantity: 100, AveragePrice: 250},
			{ID: "2", Ticker: "GAZP", Type: domain.AssetTypeStock, Quantity: 50, AveragePrice: 180},
			{ID: "3", Ticker: "LKOH", Type: domain.AssetTypeStock, Quantity: 10, AveragePrice: 8500},
			{ID: "4", Ticker: "CBON", Type: domain.AssetTypeBond, Quantity: 1000, AveragePrice: 950},
			{ID: "5", Ticker: "SU26224", Type: domain.AssetTypeBond, Quantity: 10, AveragePrice: 1000},
		},
	}
	binanceRepo := &mockRepo{assets: []domain.Asset{}}
	mockMoex := &MockMOEXClient{}
	cryptoCli := &mockCryptoClient{price: 0}

	uc := NewSyncAssetsUseCase(moexRepo, binanceRepo, cryptoCli, mockMoex)

	synced, errors := uc.Execute(context.Background())

	if len(errors) != 0 {
		t.Errorf("Expected no errors, got %v", errors)
	}

	if synced != 5 {
		t.Errorf("Expected 5 synced assets, got %d", synced)
	}
}
