// Author: Lutong.li
package repository

import (
	"context"

	"github.com/AlexLi-Dev/webook/internal/repository/cache"
)

var (
	ErrCodeSendTooMany = cache.ErrCodeSendTooMany
	ErrSystem          = cache.ErrSystem
)

type CodeRepository struct {
	cache *cache.CodeCache
}

func NewCodeRepository(codeCache *cache.CodeCache) *CodeRepository {
	return &CodeRepository{
		cache: codeCache,
	}
}

func (repo *CodeRepository) Store(ctx context.Context, biz string, phone string, code string) error {
	err := repo.cache.Set(ctx, biz, phone, code)
	switch err {
	case nil:
		return nil
	case cache.ErrCodeSendTooMany:
		return ErrCodeSendTooMany
	case cache.ErrSystem:
		return ErrSystem
	}
	return err
}

func (repo *CodeRepository) Verify(ctx context.Context, biz string, phone string, expectedCode string) (bool, error) {
	return repo.cache.Verify(ctx, biz, phone, expectedCode)
}
