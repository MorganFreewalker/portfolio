package binance

import (
	"context"
	"testing"
)

func TestBinanceClient_FetchPrice(t *testing.T) {
	client := NewBinanceClient()

	_, err := client.FetchPrice(context.Background(), "INVALID")
	if err == nil {
		t.Error("Expected error for invalid symbol")
	}
}
