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

type UserServiceInterface interface {
	SignUp(ctx context.Context, u domain.User) error
	Login(ctx context.Context, email string, password string) (domain.User, error)
	Edit(ctx context.Context, u domain.User) error
	FindById(ctx context.Context, userid int64) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	FindOrCreate(ctx context.Context, email string) (domain.User, error)
	//UpdateNonSensitiveInfo(ctx context.Context, user domain.User) error
}

var _ UserServiceInterface = (*UserService)(nil)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserServiceInterface {
	return &UserService{repo: repo}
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

func (svc *UserService) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return svc.repo.FindByEmail(ctx, email)
}

func (svc *UserService) FindByPhone(ctx context.Context, phone string) (domain.User, error) {
	panic("implement me")
	//return svc.repo.FindById(ctx, userid)
}

func (svc *UserService) Profile(ctx context.Context, userid int64) (domain.User, error) {
	//u, err := svc.repo.FindById(ctx, userid)

	return svc.repo.FindById(ctx, userid)
}

func (svc *UserService) FindOrCreate(ctx context.Context, email string) (domain.User, error) {
	// 1. 尝试查找用户
	// 快路径
	user, err := svc.repo.FindByEmail(ctx, email)
	// 2. 如果没报错，说明用户存在，直接返回
	if err == nil {
		return user, nil
	}
	// 3. 如果报错，且不是“用户不存在”，说明是数据库挂了等系统级错误，直接抛出
	if !errors.Is(err, repository.ErrUserNotFound) {
		return domain.User{}, err // 向上抛出真实错误
	}

	// 触发降级，就不走满路径了
	// 在系统资源不足，触发降级之后，不执行慢路径了
	if ctx.Value("Downgrade") == true {
		return domain.User{}, errors.New("系统降级了")
	}

	// 4. 确实是新用户（UserNotFound），进行创建
	// 慢路径
	newUser := domain.User{
		Email:    email,
		Nickname: email,
	}

	// 执行创建
	err = svc.repo.Create(ctx, newUser)
	if err != nil {
		if errors.Is(err, ErrUserDuplicateEmail) {
			return svc.repo.FindByEmail(ctx, email)
		}
		return domain.User{}, err // 创建失败直接返回错误
	}

	// 5. 创建成功后，再次查库（或者直接把 Create 返回的 user 返回）
	// 再次查库可以确保拿到数据库生成的 ID 和创建时间
	// todo:这里将来可能会有主从延时的问题
	return svc.repo.FindByEmail(ctx, email)
}

//func (svc *UserService) UpdateNonSensitiveInfo(ctx context.Context,
//	user domain.User) error {
//	// UpdateNicknameAndXXAnd
//	return svc.repo.UpdateNonZeroFields(ctx, user)
//}
