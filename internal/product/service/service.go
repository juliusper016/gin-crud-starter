package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gin-crud-starter/internal/product"
	"gin-crud-starter/internal/product/repository"

	"github.com/redis/go-redis/v9"
)

type Service struct {
	repo     *repository.Repository
	redis    *redis.Client
	cacheTTL time.Duration
}

func New(
	repo *repository.Repository,
	redisClient *redis.Client,
	cacheTTL time.Duration,
) *Service {
	return &Service{
		repo:     repo,
		redis:    redisClient,
		cacheTTL: cacheTTL,
	}
}

func (s *Service) Create(input product.CreateProductInput) (product.Product, error) {
	item := product.Product{
		Name:        input.Name,
		Description: input.Description,
		PriceCents:  input.PriceCents,
	}

	if err := s.repo.Create(&item); err != nil {
		return product.Product{}, err
	}

	return item, nil
}

func (s *Service) List(limit, offset int) ([]product.Product, int64, error) {
	return s.repo.List(limit, offset)
}

func (s *Service) GetByID(
	ctx context.Context,
	id uint,
) (product.Product, error) {
	key := productCacheKey(id)

	// Try Redis first. A cache miss or Redis error falls back to PostgreSQL.
	cached, err := s.redis.Get(ctx, key).Bytes()
	if err == nil {
		var item product.Product
		if json.Unmarshal(cached, &item) == nil {
			return item, nil
		}
	}

	item, err := s.repo.GetByID(id)
	if err != nil {
		return product.Product{}, err
	}

	// Cache the database result. A Redis write failure should not fail the API read.
	if data, err := json.Marshal(item); err == nil {
		_ = s.redis.Set(ctx, key, data, s.cacheTTL).Err()
	}

	return item, nil
}

func (s *Service) Update(
	ctx context.Context,
	id uint,
	input product.UpdateProductInput,
) (product.Product, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return product.Product{}, err
	}

	item.Name = input.Name
	item.Description = input.Description
	item.PriceCents = input.PriceCents

	if err := s.repo.Update(&item); err != nil {
		return product.Product{}, err
	}

	// Remove the old cached copy so the next read gets the updated record.
	_ = s.redis.Del(ctx, productCacheKey(id)).Err()

	return item, nil
}

func (s *Service) Delete(ctx context.Context, id uint) error {
	if _, err := s.repo.GetByID(id); err != nil {
		return err
	}

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	_ = s.redis.Del(ctx, productCacheKey(id)).Err()

	return nil
}

func productCacheKey(id uint) string {
	return fmt.Sprintf("product:%d", id)
}
