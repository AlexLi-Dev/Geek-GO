package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/AlexLi-Dev/Go_Basics/webook/internal/domain"
	"github.com/AlexLi-Dev/Go_Basics/webook/internal/repository/dao"
	"gorm.io/gorm"
)

var ErrUserDuplicateEmail = dao.ErrDuplicateEmail
var ErrUserNotFound = dao.ErrUserNotFound

type UserRepository struct {
	dao *dao.UserDAO
}

func NewUserRepository(dao *dao.UserDAO) *UserRepository {
	return &UserRepository{
		dao: dao,
	}
}

func (r *UserRepository) Create(ctx context.Context, u domain.User) error {
	// 在这一层中，就只有创建的概念了
	fmt.Println("repo:", u)
	return r.dao.Insert(ctx, dao.User{
		Id:       u.ID,
		Email:    u.Email,
		Password: u.Password,
	})
}

func (r *UserRepository) FindById(int64) {
	// 先从cache里面找
	// 再从dao里面找
	// 找到了回写的cache

}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	u, err := r.dao.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, ErrUserNotFound // 转成业务错误
		}
		return domain.User{}, err
	}
	return domain.User{
		Email:    u.Email,
		Password: u.Password,
	}, nil
}
