package moex

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"os"

	"portfolio-backend/internal/domain"
)

// MOEXClient implements FiatClient, DividendsClient, SecuritiesFetcher, and BondPaymentsClient interfaces
type MOEXClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewMOEXClient() *MOEXClient {
	// Skip TLS verification for dev environment (Alpine lacks CA certs)
	insecureSkipVerify := os.Getenv("INSECURE_SKIP_VERIFY") == "true" || os.Getenv("INSECURE_SKIP_VERIFY") == "1"
	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
		},
	}

	return &MOEXClient{
		baseURL:    "https://iss.moex.com/iss",
		httpClient: httpClient,
	}
}

type moexReponse struct {
	XMLName xml.Name `xml:"document"`
	Data    []data   `xml:"data"`
}

type data struct {
	ID   string `xml:"id,attr"`
	Rows rows   `xml:"rows"`
}

type rows struct {
	Row []moexRow `xml:"row"`
}

type moexRow struct {
	SECID     string `xml:"SECID,attr"`
	SECNAME   string `xml:"SECNAME,attr"`
	PREVPRICE string `xml:"PREVPRICE,attr"`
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

type dividendRow struct {
	SECID             string `xml:"secid,attr"`
	ISIN              string `xml:"isin,attr"`
	REGISTRYCLOSEDATE string `xml:"registryclosedate,attr"`
	VALUE             string `xml:"value,attr"`
	CURRENCYID        string `xml:"currencyid,attr"`
}

type dividendsRows struct {
	Row []dividendRow `xml:"row"`
}

type dividendsMetadata struct {
	Columns columns `xml:"columns"`
}

type columns struct {
	Column []column `xml:"column"`
}

type column struct {
	Name string `xml:"name,attr"`
	Type string `xml:"type,attr"`
}

type dividendsData struct {
	ID       string            `xml:"id,attr"`
	Metadata dividendsMetadata `xml:"metadata"`
	Rows     dividendsRows     `xml:"rows"`
}

type dividendsResponse struct {
	XMLName xml.Name        `xml:"document"`
	Data    []dividendsData `xml:"data"`
}

func (c *MOEXClient) FetchPrice(ctx context.Context, ticker string, assetType domain.AssetType) (float64, error) {
	var endpoint string
	switch assetType {
	case domain.AssetTypeStock:
		endpoint = "/engines/stock/markets/shares/boards/tqbr/securities.xml"
	case domain.AssetTypeBond:
		endpoint = "/engines/stock/markets/bonds/boards/TQOB/securities.xml"
	default:
		return 0, fmt.Errorf("unsupported asset type: %s", assetType)
	}

	url := fmt.Sprintf("%s%s?iss.meta=off", c.baseURL, endpoint)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch price: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("MOEX API error: %s", resp.Status)
	}

	var response moexReponse
	if err := xml.NewDecoder(resp.Body).Decode(&response); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	var securitiesRows []moexRow
	for _, dataElement := range response.Data {
		if dataElement.ID == "securities" {
			securitiesRows = dataElement.Rows.Row
			break
		}
	}

	if len(securitiesRows) == 0 {
		return 0, fmt.Errorf("no securities data found in response")
	}

	for _, row := range securitiesRows {
		if row.SECID == ticker {
			if row.PREVPRICE == "" {
				return 0, fmt.Errorf("no price data for ticker %s", ticker)
			}

			var price float64
			if _, err := fmt.Sscanf(row.PREVPRICE, "%f", &price); err != nil {
				return 0, fmt.Errorf("invalid price format: %w", err)
			}

			return price, nil
		}
	}

	return 0, fmt.Errorf("ticker %s not found", ticker)
}

func (c *MOEXClient) GetDividends(ctx context.Context, ticker string) (*domain.DividendsResponse, error) {
	endpoint := fmt.Sprintf("/securities/%s/dividends.xml", ticker)
	url := fmt.Sprintf("%s%s?iss.meta=off", c.baseURL, endpoint)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch dividends: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("MOEX API error: %s", resp.Status)
	}

	var response dividendsResponse
	if err := xml.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	var dividends []domain.Dividend
	for _, dataElement := range response.Data {
		if dataElement.ID == "dividends" {
			for _, row := range dataElement.Rows.Row {
				var value float64
				if _, err := fmt.Sscanf(row.VALUE, "%f", &value); err != nil {
					continue
				}
				dividends = append(dividends, domain.Dividend{
					RegistryCloseDate: row.REGISTRYCLOSEDATE,
					Value:             value,
					CurrencyID:        row.CURRENCYID,
				})
			}
			break
		}
	}

	return &domain.DividendsResponse{
		Ticker:    ticker,
		Dividends: dividends,
	}, nil
}

func (c *MOEXClient) FetchSecurities(ctx context.Context, query string) ([]domain.Asset, error) {
	url := "https://iss.moex.com/iss/securities.json"
	if query != "" {
		url = url + "?q=" + query
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch securities: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("MOEX API error: %s", resp.Status)
	}

	var result struct {
		Securities struct {
			Columns []string        `json:"columns"`
			Data    [][]interface{} `json:"data"`
		} `json:"securities"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	var securities []domain.Asset
	for _, row := range result.Securities.Data {
		if len(row) < 14 {
			continue
		}

		secID := toString(row[0])
		secName := toString(row[1])

		assetType := domain.AssetTypeStock
		resultStr := toString(row[10])
		if resultStr == "exchange_bond" || resultStr == "ofz_bond" || resultStr == "exchange_coupon" || resultStr == "exchange_note" {
			assetType = domain.AssetTypeBond
		} else if resultStr == "common_share" || resultStr == "preferred_share" || resultStr == "preferred_share_ld" {
			assetType = domain.AssetTypeStock
		}

		security := domain.Asset{
			Ticker:    secID,
			Name:      secName,
			Type:      assetType,
			ShortName: secName,
		}

		securities = append(securities, security)
	}

	return securities, nil
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}
