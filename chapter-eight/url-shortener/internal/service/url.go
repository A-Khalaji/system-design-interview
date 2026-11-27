package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"url-shortener/internal/conversion"
	"url-shortener/internal/model"
)

type URLService struct {
	db    *gorm.DB
	cache *redis.Client
}

func NewURLService(db *gorm.DB, cache *redis.Client) *URLService {
	return &URLService{
		db:    db,
		cache: cache,
	}
}

func (s *URLService) ShortenURL(ctx context.Context, originalURL string) (*model.URL, error) {
	var existingURL model.URL

	err := s.db.WithContext(ctx).
		Where("original_url = ?", originalURL).
		First(&existingURL).Error

	if err == nil {
		return &existingURL, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to find existing URL: %w", err)
	}

	id, err := conversion.GenerateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate ID: %w", err)
	}

	shortCode := conversion.EncodeBase62(id)

	url := model.URL{
		ID:          id,
		OriginalURL: originalURL,
		ShortCode:   shortCode,
	}

	if err := s.db.WithContext(ctx).Create(&url).Error; err != nil {
		var existingURL model.URL

		if findErr := s.db.WithContext(ctx).
			Where("original_url = ?", originalURL).
			First(&existingURL).Error; findErr == nil {
			return &existingURL, nil
		}

		return nil, fmt.Errorf("failed to save URL: %w", err)
	}

	return &url, nil
}

func (s *URLService) GetOriginalURL(ctx context.Context, shortCode string) (string, error) {
	cacheKey := "url:" + shortCode

	originalURL, err := s.cache.Get(ctx, cacheKey).Result()
	if err == nil {
		return originalURL, nil
	}

	var url model.URL

	err = s.db.WithContext(ctx).
		Where("short_code = ?", shortCode).
		First(&url).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", gorm.ErrRecordNotFound
		}

		return "", fmt.Errorf("failed to find URL: %w", err)
	}

	_ = s.cache.Set(ctx, cacheKey, url.OriginalURL, 24*time.Hour).Err()

	return url.OriginalURL, nil
}
