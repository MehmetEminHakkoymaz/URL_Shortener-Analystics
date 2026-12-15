package repository

import (
	"context"
	"errors"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"

	"gorm.io/gorm"
)

type postgresRepository struct {
	db *gorm.DB
}

// NewPostgresRepository needs a db opened with gorm.Config{TranslateError: true}.
func NewPostgresRepository(db *gorm.DB) ports.URLRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Save(ctx context.Context, url *domain.URL) error {
	err := r.db.WithContext(ctx).Create(url).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domain.ErrCodeTaken
	}
	return err
}

func (r *postgresRepository) GetByID(ctx context.Context, id string) (*domain.URL, error) {
	var url domain.URL
	err := r.db.WithContext(ctx).First(&url, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *postgresRepository) IncrementVisits(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&domain.URL{}).Where("id = ?", id).UpdateColumn("visits", gorm.Expr("visits + ?", 1)).Error
}
