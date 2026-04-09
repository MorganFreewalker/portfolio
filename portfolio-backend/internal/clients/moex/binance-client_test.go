package moex

import (
	"context"
	"testing"
)

func TestMOEXClient_FetchPrice(t *testing.T) {
	client := NewMOEXClient()

	_, err := client.FetchPrice(context.Background(), "INVALID", "")
	if err == nil {
		t.Error("Expected error for invalid parameters")
	}
}
