// Author: Lutong.li
package web

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexLi-Dev/webook/internal/domain"
	svcmocks "github.com/AlexLi-Dev/webook/internal/service/mocks"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestUserHandler_SignUp(t *testing.T) {
	testCases := []struct {
		name        string
		mockFunc    func(ctrl *gomock.Controller) (usvc *svcmocks.MockUserServiceInterface)
		reqBody     string
		wantCode    int
		wantMessage string
	}{
		{
			name: "注册成功",
			mockFunc: func(ctrl *gomock.Controller) (usvc *svcmocks.MockUserServiceInterface) {
				usvc = svcmocks.NewMockUserServiceInterface(ctrl)
				//cdsvc = svcmocks.NewMockCodeServiceInterface(ctrl)
				// 打桩：期望 SignUp 被调用，返回 nil
				usvc.EXPECT().SignUp(gomock.Any(), gomock.Any()).Return(nil)
				return usvc
			},
			reqBody:     `{"email":"123@qq.com","password":"123456","confirm_password":"123456"}`,
			wantCode:    http.StatusOK,
			wantMessage: "注册成功",
		},
		{},
		{},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			gin.SetMode(gin.TestMode)
			server := gin.New()
			// 用不上的穿入nil，要与上面的mockfunc对应
			h := NewUserHandler(tc.mockFunc(ctrl), nil, nil)
			h.RegisterRoutes(server)

			req, err := http.NewRequest(http.MethodPost, "/users/signup", bytes.NewBuffer([]byte(tc.reqBody)))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json")
			// 4. 构造 Resp（必须要有它来接收响应）
			resp := httptest.NewRecorder()

			// 这样调用时，gin就会执行,响应写回resp
			server.ServeHTTP(resp, req)
			assert.Equal(t, tc.wantCode, resp.Code)
			assert.Contains(t, resp.Body.String(), tc.wantMessage)
		})
	}
}

func TestMock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	usersvc := svcmocks.NewMockUserServiceInterface(ctrl)
	// 预期
	//usersvc.EXPECT().SignUp(gomock.Any(), gomock.Any()).Times(2).Return(errors.New("模拟的错误"))
	usersvc.EXPECT().SignUp(gomock.Any(), gomock.Any()).Return(errors.New("模拟的错误"))
	//usersvc.EXPECT().SignUp(gomock.Any(), gomock.Any()).Return(123)//o:54: wrong type of argument 0 to Return for *svcmocks.MockUserServiceInterface.SignUp: int is not assignable to error
	err := usersvc.SignUp(context.Background(), domain.User{Email: "123qq.com"})
	require.Error(t, err)
	assert.EqualError(t, err, "模拟的错误")
	t.Log(err)
}
