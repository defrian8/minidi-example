package repository

import (
	"context"
	"fmt"
	"minidi-example/internal/domain/asset"
	"minidi-example/internal/infrastucture"
	"time"

	"github.com/google/uuid"
)

type assetRepo struct {
	DB *infrastucture.Sqlite `di:"sqlite"`
}

func NewSQLiteAssetRepo() asset.AssetRepository {
	return &assetRepo{}
}

func (r *assetRepo) Create(ctx context.Context, asset *asset.Asset) error {
	now := time.Now()
	asset.ID = uuid.New().String()
	asset.CreatedAt = now
	asset.UpdatedAt = now

	_, err := r.DB.ExecContext(ctx,
		`INSERT INTO assets (id, name, category, quantity, price, created_at, updated_at) 
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		asset.ID, asset.Name, asset.Category, asset.Quantity, asset.Price, asset.CreatedAt, asset.UpdatedAt)
	return err
}

func (r *assetRepo) GetByID(ctx context.Context, id string) (*asset.Asset, error) {
	a := &asset.Asset{}
	err := r.DB.QueryRowContext(ctx,
		`SELECT id, name, category, quantity, price, created_at, updated_at FROM assets WHERE id = ?`, id).
		Scan(&a.ID, &a.Name, &a.Category, &a.Quantity, &a.Price, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get asset: %w", err)
	}
	return a, nil
}

func (r *assetRepo) List(ctx context.Context) ([]*asset.Asset, error) {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT id, name, category, quantity, price, created_at, updated_at FROM assets ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var assets []*asset.Asset
	for rows.Next() {
		a := &asset.Asset{}
		if err := rows.Scan(&a.ID, &a.Name, &a.Category, &a.Quantity, &a.Price, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}

		assets = append(assets, a)
	}

	return assets, nil
}

func (r *assetRepo) Update(ctx context.Context, asset *asset.Asset) error {
	asset.UpdatedAt = time.Now()

	_, err := r.DB.ExecContext(ctx,
		`UPDATE assets SET name=?, category=?, quantity=?, price=?, updated_at=? WHERE id=?`,
		asset.Name, asset.Category, asset.Quantity, asset.Price, asset.UpdatedAt, asset.ID)

	return err
}

func (r *assetRepo) Delete(ctx context.Context, id string) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM assets WHERE id = ?`, id)

	return err
}
