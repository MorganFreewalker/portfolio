package usecases

import (
	"context"
	"fmt"

	"portfolio-backend/internal/domain"
)

type GetDividendsUseCase struct {
	moexCli domain.DividendsClient
}

func NewGetDividendsUseCase(moexCli domain.DividendsClient) *GetDividendsUseCase {
	return &GetDividendsUseCase{
		moexCli: moexCli,
	}
}

func (u *GetDividendsUseCase) Execute(ctx context.Context, ticker string) (*domain.DividendsResponse, error) {
	if ticker == "" {
		return nil, fmt.Errorf("ticker is required")
	}

	return u.moexCli.GetDividends(ctx, ticker)
}
