//go:build wireinject
// +build wireinject

// Author: Lutong.li
package startup

import (
	"github.com/AlexLi-Dev/webook/internal/repository"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
	"github.com/AlexLi-Dev/webook/internal/service"
	"github.com/AlexLi-Dev/webook/internal/web"
	"github.com/google/wire"
	"gorm.io/gorm"
)

func InitArticleHandler(db *gorm.DB) *web.ArticleHandler {
	wire.Build(
		dao.NewGORMArticleDao,
		repository.NewArticleRepository,
		service.NewArticleService,
		web.NewArticleHandler,
	)
	return nil
}
