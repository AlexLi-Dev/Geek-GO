// Author: Lutong.li
package service

import (
	"context"

	"github.com/AlexLi-Dev/webook/internal/domain"
	events "github.com/AlexLi-Dev/webook/internal/events/article"
	"github.com/AlexLi-Dev/webook/internal/repository"
)

type ArticleService interface {
	Save(ctx context.Context, art domain.Article) (int64, error)
	// 新增publish接口
}

type articleService struct {
	repo     repository.ArticleRepository
	producer events.Producer
}

func NewArticleService(repo repository.ArticleRepository) ArticleService {
	return &articleService{
		repo: repo,
	}
}

func (a *articleService) Save(ctx context.Context, art domain.Article) (int64, error) {
	if art.Id > 0 {
		err := a.repo.Update(ctx, art)
		return art.Id, err
	}
	return a.repo.Create(ctx, art)

}

func (svc *articleService) Publish(ctx context.Context, id int64, uid int64) error {
	svc.producer.ProduceReadEvent(
		ctx,
		events.ReadEvent{
			Uid: uid,
			Aid: id,
		},
	)
}
