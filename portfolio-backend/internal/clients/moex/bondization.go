package moex

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"portfolio-backend/internal/domain"
)

type moexBondizationData struct {
	ID   string       `json:"id"`
	Rows moexBondRows `json:"rows"`
}

type moexBondRows struct {
	Row []map[string]string `json:"row"`
}

type moexBondizationResponse struct {
	Data []moexBondizationData `json:"data"`
}

func (c *MOEXClient) GetBondPayments(ticker string, from, till string) (*domain.BondPaymentsResponse, error) {
	endpoint := fmt.Sprintf("/statistics/engines/stock/markets/bonds/bondization.json?ticker=%s&from=%s&till=%s", ticker, from, till)
	url := fmt.Sprintf("%s%s?iss.meta=off", c.baseURL, endpoint)

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bond payments: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("MOEX API error: %s", resp.Status)
	}

	var response moexBondizationResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	bondPayments := &domain.BondPaymentsResponse{}

	for _, dataElement := range response.Data {
		if dataElement.ID == "coupons" {
			for _, row := range dataElement.Rows.Row {
				var couponValue, faceValue float64
				fmt.Sscanf(row["COUPONVALUE"], "%f", &couponValue)
				fmt.Sscanf(row["FACEVALUE"], "%f", &faceValue)
				bondPayments.CouponPayments = append(bondPayments.CouponPayments, domain.CouponPayment{
					RegistryCloseDate: row["REGISTRYCLOSEDATE"],
					PaymentDate:       row["PAYMENTDATE"],
					CouponValue:       couponValue,
					FaceValue:         faceValue,
				})
			}
		} else if dataElement.ID == "amortizations" {
			for _, row := range dataElement.Rows.Row {
				var paymentValue, faceValue float64
				fmt.Sscanf(row["PAYMENTVALUE"], "%f", &paymentValue)
				fmt.Sscanf(row["FACEVALUE"], "%f", &faceValue)
				bondPayments.AmortizationPayments = append(bondPayments.AmortizationPayments, domain.AmortizationPayment{
					RegistryCloseDate: row["REGISTRYCLOSEDATE"],
					PaymentDate:       row["PAYMENTDATE"],
					PaymentValue:      paymentValue,
					FaceValue:         faceValue,
				})
			}
		}
	}

	return bondPayments, nil
}
