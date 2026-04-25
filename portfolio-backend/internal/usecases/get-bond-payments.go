package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type GetBondPaymentsUseCase struct {
	moexCli domain.BondPaymentsClient
}

func NewGetBondPaymentsUseCase(
	moexCli domain.BondPaymentsClient,
) *GetBondPaymentsUseCase {
	return &GetBondPaymentsUseCase{
		moexCli: moexCli,
	}
}

func (u *GetBondPaymentsUseCase) Execute(
	ctx context.Context,
	ticker string,
	from, till string,
) (*domain.BondPaymentsResponse, error) {
	return u.moexCli.GetBondPayments(ticker, from, till)
}
