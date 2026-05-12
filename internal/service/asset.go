package service

import (
	"context"
	"fmt"
	"minidi-example/internal/domain/asset"
)

type AssetService interface {
	CreateAsset(ctx context.Context, req asset.Asset) (*asset.Asset, error)
	GetAsset(ctx context.Context, id string) (*asset.Asset, error)
	ListAssets(ctx context.Context) ([]*asset.Asset, error)
	UpdateAsset(ctx context.Context, id string, req asset.Asset) (*asset.Asset, error)
	DeleteAsset(ctx context.Context, id string) error
}

type Asset struct {
	AssetRepository asset.AssetRepository `di:"assetRepository"`
}

func NewAssetService() AssetService {
	return &Asset{}
}

func (s *Asset) CreateAsset(ctx context.Context, req asset.Asset) (*asset.Asset, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}
	if err := s.AssetRepository.Create(ctx, &req); err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}
	return &req, nil
}

func (s *Asset) GetAsset(ctx context.Context, id string) (*asset.Asset, error) {
	return s.AssetRepository.GetByID(ctx, id)
}

func (s *Asset) ListAssets(ctx context.Context) ([]*asset.Asset, error) {
	return s.AssetRepository.List(ctx)
}

func (s *Asset) UpdateAsset(ctx context.Context, id string, req asset.Asset) (*asset.Asset, error) {
	existing, err := s.AssetRepository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	existing.Name = req.Name
	existing.Category = req.Category
	existing.Quantity = req.Quantity
	existing.Price = req.Price

	if err := s.AssetRepository.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("failed to update asset: %w", err)
	}
	return existing, nil
}

func (s *Asset) DeleteAsset(ctx context.Context, id string) error {
	return s.AssetRepository.Delete(ctx, id)
}
