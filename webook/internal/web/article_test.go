// Author: Lutong.li
package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexLi-Dev/webook/internal/Response"
	"github.com/AlexLi-Dev/webook/internal/service"
	svcmocks "github.com/AlexLi-Dev/webook/internal/service/mocks"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestArticleHandler_Publish(t *testing.T) {
	testCases := []struct {
		name        string
		mockFunc    func(ctrl *gomock.Controller) service.ArticleService
		reqBody     string
		wantCode    int
		wantResp Response.Result
	}{
		{
			name: "新建并发表",
			mockFunc: func(ctrl *gomock.Controller) service.ArticleService {
				return nil
			},
			reqBody: `
{
	"title":"我的标题",
	"content": "我的内容"
}
`, // 也可以定一个article结构体，我这样是为了可以测试bind的方法，看个人习惯即可
			wantCode: http.StatusOK,
			wantResp: Response.Result{
							Data: 1,
							Msg:  "ok",
			},
		},
		{},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			gin.SetMode(gin.TestMode)
			server := gin.New()
			// 用不上的穿入nil，要与上面的mockfunc对应
			h := NewArticleHandler(tc.mockFunc(ctrl))
			h.RegisterRoutes(server)

			req, err := http.NewRequest(http.MethodPost, "/articles/publish", bytes.NewBuffer([]byte(tc.reqBody)))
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
			if resp.Code != 200 {
				return
			}
			var webResp Response.Result
			err = json.NewDecoder(resp.Body).Decode(&webResp)
			require.NoError(t, err)
			assert.Equal(t, tc.wantResp, webResp)
		})
	}
}
}
