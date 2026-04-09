package usecases

import (
	"context"

	"portfolio-backend/internal/domain"
)

type DeleteAssetUseCase struct {
	assetRepo domain.AssetRepository
}

func NewDeleteAssetUseCase(assetRepo domain.AssetRepository) *DeleteAssetUseCase {
	return &DeleteAssetUseCase{assetRepo: assetRepo}
}

func (u *DeleteAssetUseCase) Execute(ctx context.Context, id string) error {
	return u.assetRepo.Delete(ctx, id)
}
