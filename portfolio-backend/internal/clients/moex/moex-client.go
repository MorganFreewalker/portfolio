package moex

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"

	"portfolio-backend/internal/domain"
)

type MOEXClient struct {
	baseURL string
}

func NewMOEXClient() *MOEXClient {
	return &MOEXClient{
		baseURL: "https://iss.moex.com/iss",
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

	resp, err := http.DefaultClient.Do(req)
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


func (c *MOEXClient) parseXMLToObjects(resp *http.Response, v *moexReponse) error {
	var response moexReponse
	if err := xml.NewDecoder(resp.Body).Decode(&response); err != nil {
		return err
	}
	*v = response
	return nil
}
