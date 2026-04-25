package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type DeleteAssetUseCase struct {
	assetRepo domain.MOEXAssetRepository
}

func NewDeleteAssetUseCase(
	assetRepo domain.MOEXAssetRepository,
) *DeleteAssetUseCase {
	return &DeleteAssetUseCase{
		assetRepo: assetRepo,
	}
}

func (u *DeleteAssetUseCase) Execute(
	ctx context.Context,
	ticker string,
) error {
	return u.assetRepo.Delete(ctx, ticker)
}
