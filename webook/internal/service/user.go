package service

import (
	"context"
	"errors"

	"github.com/AlexLi-Dev/webook/internal/domain"
	"github.com/AlexLi-Dev/webook/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var ErrUserDuplicateEmail = repository.ErrUserDuplicateEmail
var ErrInvalidUserorPassword = errors.New("邮箱或密码错误")
var ErrUserNotFound = repository.ErrUserNotFound

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (svc *UserService) SignUp(ctx context.Context, u domain.User) error {
	// 考虑加密问题
	hashed, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashed) //  []byte → string

	return svc.repo.Create(ctx, u)
}

func (svc *UserService) Login(ctx context.Context, email string, password string) (domain.User, error) {
	// 1. 查用户
	u, err := svc.repo.FindByEmail(ctx, email)

	if err != nil {
		// 用户不存在，返回统一错误
		if errors.Is(err, repository.ErrUserNotFound) {
			return domain.User{}, ErrUserNotFound
		}
		return domain.User{}, err
	}
	// 2. 比对密码
	if err = bcrypt.CompareHashAndPassword(
		[]byte(u.Password), []byte(password)); err != nil {
		return domain.User{}, ErrInvalidUserorPassword
	}

	// 3. 返回用户
	return u, err
}

func (svc *UserService) Edit(ctx context.Context, u domain.User) error {
	// 构造要更新的数据
	// 生日解析
	return svc.repo.Update(ctx, u)
}

func (svc *UserService) FindById(ctx context.Context, userid int64) (domain.User, error) {
	return svc.repo.FindById(ctx, userid)
}

func (svc *UserService) Profile(ctx context.Context, userid int64) (domain.User, error) {
	//u, err := svc.repo.FindById(ctx, userid)

	return svc.repo.FindById(ctx, userid)

}
