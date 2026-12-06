// Author: Lutong.li
package repository

import (
	"context"

	"github.com/AlexLi-Dev/webook/internal/domain"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
)

type ArticleRepository interface {
	Create(ctx context.Context, art domain.Article) (int64, error)
	Update(ctx context.Context, art domain.Article) error
	// 同步
	//Sync(ctx context.Context, art domain.Article) (int64, err or)
}

type CachedArticleRepository struct {
	dao dao.ArticleDao
}

func NewArticleRepository(dao dao.ArticleDao) ArticleRepository {
	return &CachedArticleRepository{
		dao: dao,
	}
}

func (r *CachedArticleRepository) Create(ctx context.Context, art domain.Article) (int64, error) {
	return r.dao.Insert(ctx, dao.Article{
		Title:    art.Title,
		Content:  art.Content,
		AuthorId: art.Author.Id,
	})
}

func (r *CachedArticleRepository) Update(ctx context.Context, art domain.Article) error {
	return r.dao.UpdateByID(ctx, dao.Article{
		Id:       art.Id,
		Title:    art.Title,
		Content:  art.Content,
		AuthorId: art.Author.Id,
	})

}
