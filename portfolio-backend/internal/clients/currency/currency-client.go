package currency

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type CurrencyClient struct {
	baseURL string
	httpCli *http.Client
}

func NewCurrencyClient() *CurrencyClient {
	return &CurrencyClient{
		baseURL: "https://iss.moex.com/iss",
		httpCli: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type CurrencyRate struct {
	Currency   string  `json:"currency"`
	Rate       float64 `json:"rate"`
	LastUpdate string  `json:"last_update"`
}

type moexCurrencyResponse struct {
	Data struct {
		Columns []string `json:"columns"`
		Rows    [][]any  `json:"rows"`
	} `json:"data"`
}

func (c *CurrencyClient) GetUSDToRUB(ctx context.Context) (float64, error) {
	endpoint := "/engines/currency/markets/selt/boards/cets/securities/USD000000TOD.json"
	resp, err := c.httpCli.Get(c.baseURL + endpoint)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch USD rate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("MOEX API error: %s", resp.Status)
	}

	var response moexCurrencyResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(response.Data.Rows) == 0 {
		return 0, fmt.Errorf("no USD quote data found")
	}

	row := response.Data.Rows[0]
	for i, col := range response.Data.Columns {
		if col == "lc_lo" { // last close price
			if val, ok := row[i].(float64); ok {
				return val, nil
			}
		}
	}

	return 0, fmt.Errorf("USD price field not found")
}

func (c *CurrencyClient) GetEURToRUB(ctx context.Context) (float64, error) {
	endpoint := "/engines/currency/markets/selt/boards/cets/securities/EUR_RUB__TOD.json"
	resp, err := c.httpCli.Get(c.baseURL + endpoint)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch EUR rate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("MOEX API error: %s", resp.Status)
	}

	var response moexCurrencyResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(response.Data.Rows) == 0 {
		return 0, fmt.Errorf("no EUR quote data found")
	}

	row := response.Data.Rows[0]
	for i, col := range response.Data.Columns {
		if col == "lc_lo" {
			if val, ok := row[i].(float64); ok {
				return val, nil
			}
		}
	}

	return 0, fmt.Errorf("EUR price field not found")
}

func (c *CurrencyClient) GetCNYToRUB(ctx context.Context) (float64, error) {
	endpoint := "/engines/currency/markets/selt/boards/cets/securities/CNYRUB_TOD.json"
	resp, err := c.httpCli.Get(c.baseURL + endpoint)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch CNY rate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("MOEX API error: %s", resp.Status)
	}

	var response moexCurrencyResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(response.Data.Rows) == 0 {
		return 0, fmt.Errorf("no CNY quote data found")
	}

	row := response.Data.Rows[0]
	for i, col := range response.Data.Columns {
		if col == "lc_lo" {
			if val, ok := row[i].(float64); ok {
				return val, nil
			}
		}
	}

	return 0, fmt.Errorf("CNY price field not found")
}
