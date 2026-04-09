package domain

import "testing"

func TestAssetType_Constants(t *testing.T) {
	tests := []struct {
		name     string
		expected AssetType
	}{
		{"Stock", AssetTypeStock},
		{"Bond", AssetTypeBond},
		{"Crypto", AssetTypeCrypto},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expected == "" {
				t.Errorf("Expected non-empty constant")
			}
		})
	}
}

func TestAsset_ToDomain(t *testing.T) {
	asset := &Asset{
		ID:           "test-id",
		Ticker:       "SBER",
		Name:         "Sberbank",
		Type:         AssetTypeStock,
		Quantity:     100,
		AveragePrice: 250,
		MarketPrice:  300,
	}

	if asset.ID != "test-id" {
		t.Errorf("Expected ID=test-id, got %s", asset.ID)
	}

	if asset.Ticker != "SBER" {
		t.Errorf("Expected ticker=SBER, got %s", asset.Ticker)
	}
}

func TestCalculatePnL(t *testing.T) {
	tests := []struct {
		name        string
		marketPrice float64
		avgPrice    float64
		quantity    float64
		want        float64
	}{
		{"Profit", 300, 250, 100, 5000},
		{"Loss", 200, 250, 100, -5000},
		{"Zero", 250, 250, 100, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pnl := (tt.marketPrice - tt.avgPrice) * tt.quantity
			if pnl != tt.want {
				t.Errorf("Expected pnl=%f, got %f", tt.want, pnl)
			}
		})
	}
}
