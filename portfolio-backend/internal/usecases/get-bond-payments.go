package usecases

import (
	"context"
	"fmt"

	"portfolio-backend/internal/domain"
)

type GetBondPaymentsUseCase struct {
	moexCli domain.BondPaymentsClient
}

func NewGetBondPaymentsUseCase(moexCli domain.BondPaymentsClient) *GetBondPaymentsUseCase {
	return &GetBondPaymentsUseCase{
		moexCli: moexCli,
	}
}

func (u *GetBondPaymentsUseCase) Execute(ctx context.Context, ticker string, from, till string) (*domain.BondPaymentsResponse, error) {
	if ticker == "" {
		return nil, fmt.Errorf("ticker is required")
	}
	if from == "" {
		return nil, fmt.Errorf("from date is required")
	}
	if till == "" {
		return nil, fmt.Errorf("till date is required")
	}

	return u.moexCli.GetBondPayments(ticker, from, till)
}
