package repository

import (
	"context"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"

	"gorm.io/gorm"
)

type postgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) ports.URLRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Save(ctx context.Context, url *domain.URL) error {
	return r.db.WithContext(ctx).Create(url).Error
}

func (r *postgresRepository) GetByID(ctx context.Context, id string) (*domain.URL, error) {
	var url domain.URL
	if err := r.db.WithContext(ctx).First(&url, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *postgresRepository) IncrementVisits(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&domain.URL{}).Where("id = ?", id).UpdateColumn("visits", gorm.Expr("visits + ?", 1)).Error
}
