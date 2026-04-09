package usecases

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"time"

	"portfolio-backend/internal/domain"
)

type GetHistoricalPricesUseCase struct {
	moexCli domain.FiatClient
}

func NewGetHistoricalPricesUseCase(moexCli domain.FiatClient) *GetHistoricalPricesUseCase {
	return &GetHistoricalPricesUseCase{
		moexCli: moexCli,
	}
}

type candlesResponse struct {
	XMLName xml.Name `xml:"document"`
	Data    []data   `xml:"data"`
}

type data struct {
	ID   string `xml:"id,attr"`
	Rows rows   `xml:"rows"`
}

type rows struct {
	Row []candleRow `xml:"row"`
}

type candleRow struct {
	START  string `xml:"START,attr"`
	OPEN   string `xml:"OPEN,attr"`
	CLOSE  string `xml:"CLOSE,attr"`
	HIGH   string `xml:"HIGH,attr"`
	LOW    string `xml:"LOW,attr"`
	VOLUME string `xml:"VOLUME,attr"`
	VALUE  string `xml:"VALUE,attr"`
	SECID  string `xml:"SECID,attr"`
}

type HistoricalPrice struct {
	Date      time.Time `json:"date"`
	Open      float64   `json:"open"`
	Close     float64   `json:"close"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Volume    int64     `json:"volume"`
	Value     float64   `json:"value"`
	Change    float64   `json:"change"`
	ChangePct float64   `json:"change_pct"`
}

type GetHistoricalPricesResponse struct {
	Ticker string            `json:"ticker"`
	Prices []HistoricalPrice `json:"prices"`
	Period string            `json:"period"`
	Total  int               `json:"total"`
}

func (u *GetHistoricalPricesUseCase) Execute(
	ctx context.Context,
	ticker string,
	period string,
	dateFrom string,
	dateTo string,
) (*GetHistoricalPricesResponse, error) {
	if ticker == "" {
		return nil, fmt.Errorf("ticker is required")
	}
	if period == "" {
		period = "1"
	}

	endpoint := "/engines/stock/markets/shares/securities/candles.xml"
	baseURL := "https://iss.moex.com/iss"
	url := fmt.Sprintf("%s%s?iss.meta=off&secid=%s", baseURL, endpoint, ticker)

	if dateFrom != "" {
		url += fmt.Sprintf("&from=%s", dateFrom)
	}
	if dateTo != "" {
		url += fmt.Sprintf("&till=%s", dateTo)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("MOEX API error: %s", resp.Status)
	}

	var response candlesResponse
	if err := xml.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	var candles []candleRow
	for _, dataElement := range response.Data {
		if dataElement.ID == "candles" {
			candles = dataElement.Rows.Row
			break
		}
	}

	if len(candles) == 0 {
		return &GetHistoricalPricesResponse{
			Ticker: ticker,
			Prices: []HistoricalPrice{},
			Period: period,
			Total:  0,
		}, nil
	}

	prices := make([]HistoricalPrice, len(candles))
	for i, c := range candles {
		var open, close, high, low float64
		var volume int64
		var value float64

		fmt.Sscanf(c.OPEN, "%f", &open)
		fmt.Sscanf(c.CLOSE, "%f", &close)
		fmt.Sscanf(c.HIGH, "%f", &high)
		fmt.Sscanf(c.LOW, "%f", &low)
		fmt.Sscanf(c.VOLUME, "%d", &volume)
		fmt.Sscanf(c.VALUE, "%f", &value)

		dateTime, err := time.Parse("2006-01-02", c.START)
		if err != nil {
			continue
		}

		change := close - open
		changePct := 0.0
		if open > 0 {
			changePct = (change / open) * 100
		}

		prices[i] = HistoricalPrice{
			Date:      dateTime,
			Open:      open,
			Close:     close,
			High:      high,
			Low:       low,
			Volume:    volume,
			Value:     value,
			Change:    change,
			ChangePct: changePct,
		}
	}

	for i, j := 0, len(prices)-1; i < j; i, j = i+1, j-1 {
		prices[i], prices[j] = prices[j], prices[i]
	}

	return &GetHistoricalPricesResponse{
		Ticker: ticker,
		Prices: prices,
		Period: period,
		Total:  len(prices),
	}, nil
}

func (u *GetHistoricalPricesUseCase) GetHistoricalPricesForAssets(
	ctx context.Context,
	asset *domain.Asset,
	period string,
	dateFrom string,
	dateTo string,
) (*HistoricalPrice, error) {
	ticker := asset.Ticker
	var endpoint string

	switch asset.Type {
	case domain.AssetTypeStock:
		endpoint = "/engines/stock/markets/shares/securities/candles.xml"
	case domain.AssetTypeBond:
		endpoint = "/engines/stock/markets/bonds/securities/candles.xml"
	default:
		return nil, fmt.Errorf("unsupported asset type: %s", asset.Type)
	}

	baseURL := "https://iss.moex.com/iss"
	url := fmt.Sprintf("%s%s?iss.meta=off&secid=%s", baseURL, endpoint, ticker)

	if dateFrom != "" {
		url += fmt.Sprintf("&from=%s", dateFrom)
	}
	if dateTo != "" {
		url += fmt.Sprintf("&till=%s", dateTo)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("MOEX API error: %s", resp.Status)
	}

	var response candlesResponse
	if err := xml.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	var candles []candleRow
	for _, dataElement := range response.Data {
		if dataElement.ID == "candles" {
			candles = dataElement.Rows.Row
			break
		}
	}

	if len(candles) == 0 {
		return nil, fmt.Errorf("no candle data found for %s", ticker)
	}

	lastCandle := candles[len(candles)-1]

	var open, close, high, low float64
	fmt.Sscanf(lastCandle.OPEN, "%f", &open)
	fmt.Sscanf(lastCandle.CLOSE, "%f", &close)
	fmt.Sscanf(lastCandle.HIGH, "%f", &high)
	fmt.Sscanf(lastCandle.LOW, "%f", &low)

	dateTime, err := time.Parse("2006-01-02", lastCandle.START)
	if err != nil {
		return nil, fmt.Errorf("failed to parse date: %w", err)
	}

	change := close - open
	changePct := 0.0
	if open > 0 {
		changePct = (change / open) * 100
	}

	return &HistoricalPrice{
		Date:      dateTime,
		Open:      open,
		Close:     close,
		High:      high,
		Low:       low,
		Change:    change,
		ChangePct: changePct,
	}, nil
}
