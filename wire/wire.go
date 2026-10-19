//go:build wireinject
// +build wireinject

package wire // 这里的包名要和你所在文件夹的一致

import (
	"wire/repository"

	"wire/repository/dao"

	"github.com/google/wire" // ✅ 必须引入这个包
)

func InitUserRepository() *repository.UserRepository {
	wire.Build( // ✅ wire.Build 必须在函数内部
		dao.NewUserDAO,
		repository.NewUserRepository,
		InitDB,
	)

	return nil // ✅ 必须有返回值占位
}
