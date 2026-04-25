package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type GetDividendsUseCase struct {
	moexCli domain.FiatClient
}

func NewGetDividendsUseCase(
	moexCli domain.FiatClient,
) *GetDividendsUseCase {
	return &GetDividendsUseCase{
		moexCli: moexCli,
	}
}

func (u *GetDividendsUseCase) Execute(
	ctx context.Context,
	ticker string,
) (*domain.DividendsResponse, error) {
	return nil, nil
}
