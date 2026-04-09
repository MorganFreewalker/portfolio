package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type BinanceClient struct {
	baseURL string
}

type ResponseData struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}

func NewBinanceClient() *BinanceClient {
	return &BinanceClient{
		baseURL: "https://api.binance.com",
	}
}

func (c *BinanceClient) FetchPrice(ctx context.Context, symbol string) (float64, error) {
	url := fmt.Sprintf("%s/api/v3/ticker/price?symbol=%s", c.baseURL, symbol)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch price: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("binance API error: %s", resp.Status)
	}

	var data ResponseData

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	var price float64
	if _, err := fmt.Sscanf(data.Price, "%f", &price); err != nil {
		return 0, fmt.Errorf("invalid price format: %w", err)
	}

	return price, nil
}
