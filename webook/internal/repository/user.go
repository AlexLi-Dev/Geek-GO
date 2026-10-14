package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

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

func (r *UserRepository) FindById(ctx context.Context, userid int64) (domain.User, error) {
	// 先从cache里面找
	// 再从dao里面找
	// 找到了回写的cache
	user, err := r.dao.FindByID(ctx, userid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, ErrUserNotFound // 转成业务错误
		}
		return domain.User{}, err
	}
	t := ""
	if user.Birthday != nil {
		t = user.Birthday.Format("2006-01-02")
	}
	return domain.User{
		ID:       user.Id,
		Email:    user.Email,
		Nickname: user.Nickname,
		Birthday: t,
		AboutMe:  user.AboutMe,
	}, nil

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
		ID:       u.Id,
		Email:    u.Email,
		Password: u.Password,
	}, nil
}

func (r *UserRepository) Update(ctx context.Context, u domain.User) error {
	var daouser = dao.User{
		Id:       u.ID,
		Nickname: u.Nickname,
		AboutMe:  u.AboutMe,
	}
	if u.Birthday != "" {
		t, err := time.Parse("2006-01-02", u.Birthday)
		if err != nil {
			return err
		}
		daouser.Birthday = &t
	}
	return r.dao.Update(ctx, daouser)
}
