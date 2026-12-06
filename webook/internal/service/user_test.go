// Author: Lutong.li
package service

import (
	"context"
	"errors"
	"testing"

	"github.com/AlexLi-Dev/webook/internal/domain"
	"github.com/AlexLi-Dev/webook/internal/repository"
	"github.com/AlexLi-Dev/webook/internal/repository/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// (ctx context.Context, email string, password string)
func TestUserService_Login(t *testing.T) {
	// 真实的 bcrypt 哈希（对应密码 "123456"）
	hashedPassword := "$2a$10$HlKHYJNg0m.szPKntqVZROEAKr5ApNkN3CWUWZPjcwiq8yZ//PGC2"

	testCases := []struct {
		name     string
		mock     func(ctrl *gomock.Controller) repository.UserRepository
		email    string
		password string
		wantUser domain.User
		wantErr  error
	}{
		{
			name: "登陆成功",
			mock: func(ctrl *gomock.Controller) repository.UserRepository {
				userRepo := repomocks.NewMockUserRepository(ctrl)
				userRepo.EXPECT().FindByEmail(gomock.Any(), gomock.Any()).Return(domain.User{
					Email:    "2111119911121@qq.com",
					Password: hashedPassword,
				}, nil)
				return userRepo
			},
			email:    "2111119911121@qq.com",
			password: "123456",
			wantUser: domain.User{
				Email:    "2111119911121@qq.com",
				Password: hashedPassword,
			},
			wantErr: nil,
		},
		{
			name: "用户不存在",
			mock: func(ctrl *gomock.Controller) repository.UserRepository {
				userRepo := repomocks.NewMockUserRepository(ctrl)
				userRepo.EXPECT().FindByEmail(gomock.Any(), gomock.Any()).Return(domain.User{}, repository.ErrUserNotFound)
				return userRepo
			},
			email:    "21111@qq.com",
			password: "123456",
			wantUser: domain.User{},
			wantErr:  repository.ErrUserNotFound,
		},
		{
			name: "DB系统错误",
			mock: func(ctrl *gomock.Controller) repository.UserRepository {
				userRepo := repomocks.NewMockUserRepository(ctrl)
				userRepo.EXPECT().FindByEmail(gomock.Any(), gomock.Any()).Return(domain.User{}, errors.New("db系统错误"))
				return userRepo
			},
			email:    "21111@qq.com",
			password: "123456",
			wantUser: domain.User{},
			wantErr:  errors.New("db系统错误"),
		},
		{
			name: "密码不对",
			mock: func(ctrl *gomock.Controller) repository.UserRepository {
				userRepo := repomocks.NewMockUserRepository(ctrl)
				userRepo.EXPECT().FindByEmail(gomock.Any(), gomock.Any()).Return(domain.User{}, ErrInvalidUserorPassword)
				return userRepo
			},
			email:    "2111119911121@qq.com",
			password: "1234556",
			wantUser: domain.User{},
			wantErr:  ErrInvalidUserorPassword,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			svc := NewUserService(tc.mock(ctrl))
			u, err := svc.Login(context.Background(), tc.email, tc.password)
			assert.Equal(t, tc.wantErr, err)
			assert.Equal(t, tc.wantUser, u)
		})
	}
}
