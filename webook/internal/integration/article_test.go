// Author: Lutong.li
package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AlexLi-Dev/webook/internal/integration/startup"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
	ijwt "github.com/AlexLi-Dev/webook/internal/web/jwt"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

// 测试套件
type ArticleTestSuite struct {
	suite.Suite
	server *gin.Engine
	db     *gorm.DB
}

func (s *ArticleTestSuite) SetupSuite() {
	s.db = startup.InitDB()
	hdl := startup.InitArticleHandler(s.db)
	server := gin.Default()
	server.Use(func(ctx *gin.Context) {
		ctx.Set("claims", ijwt.UserClaims{
			Uid: 1,
		})
	})
	hdl.RegisterRoutes(server)
	s.server = server
}

func (s *ArticleTestSuite) TestABC() {
	s.T().Log("hello, 测试套件")
}

func (s *ArticleTestSuite) TestEdit() {
	t := s.T()
	testCases := []struct {
		name string
		art  Article

		//基成测试需要准备数据
		before func(t *testing.T)

		// 基成测试需要清理数据
		after func(t *testing.T)
		// http响应码
		wantCode int

		wantRes Resule[int64]
	}{
		{
			name: "新建帖子",
			before: func(t *testing.T) {
			},
			after: func(t *testing.T) {
				var art dao.Article

				err := s.db.Where("id = ?", 1).First(&art).Error
				assert.NoError(t, err)
				assert.True(t, art.Ctime > 0)
				assert.True(t, art.Utime > 0)
				art.Ctime = 0
				art.Utime = 0
				assert.Equal(t, dao.Article{
					Id:       1,
					Title:    "我的标题",
					Content:  "我的内容",
					AuthorId: 1,
				}, art)

				s.db.Exec("TRUNCATE TABLE articles")
			},
			art: Article{
				Title:   "我的标题",
				Content: "我的内容",
			},
			wantCode: http.StatusOK,
			wantRes: Resule[int64]{
				Data: 1,
				Msg:  "OK",
			},
		},

		{
			name: "修改帖子",
			before: func(t *testing.T) {
				now := time.Now().UnixMilli()
				err := s.db.Create(&dao.Article{
					Id:       1,
					Title:    "我的标题",
					Content:  "我的内容",
					AuthorId: 1,
					Ctime:    now,
					Utime:    now,
				}).Error
				assert.NoError(t, err)
			},
			after: func(t *testing.T) {
				var art dao.Article

				err := s.db.Where("id = ?", 1).First(&art).Error
				assert.NoError(t, err)
				assert.True(t, art.Ctime > 0)
				assert.True(t, art.Utime > 0)
				art.Ctime = 0
				art.Utime = 0
				assert.Equal(t, dao.Article{
					Id:       1,
					Title:    "新的标题",
					Content:  "新的内容",
					AuthorId: 1,
				}, art)

				s.db.Exec("TRUNCATE TABLE articles")
			},
			art: Article{
				Id:      1,
				Title:   "新的标题",
				Content: "新的内容",
			},
			wantCode: http.StatusOK,
			wantRes: Resule[int64]{
				Data: 1,
				Msg:  "OK",
			},
		},
		{
			name: "修改别人的帖子",
			before: func(t *testing.T) {
				err := s.db.Create(&dao.Article{
					Id:       1,
					Title:    "我的标题",
					Content:  "我的内容",
					AuthorId: 22,
					Ctime:    123,
					Utime:    123,
				}).Error
				assert.NoError(t, err)
			},
			after: func(t *testing.T) {
				var art dao.Article

				err := s.db.Where("id = ?", 1).First(&art).Error
				assert.NoError(t, err)
				assert.True(t, art.Ctime > 0)
				assert.True(t, art.Utime > 0)
				assert.Equal(t, dao.Article{
					Id:       1,
					Title:    "我的标题",
					Content:  "我的内容",
					Ctime:    123,
					Utime:    123,
					AuthorId: 22,
				}, art)

				s.db.Exec("TRUNCATE TABLE articles")
			},
			art: Article{
				Id:      1,
				Title:   "新的标题",
				Content: "新的内容",
			},
			wantCode: http.StatusOK,
			wantRes: Resule[int64]{
				Code: 5,
				Msg:  "系统错误",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.before(t)
			reqBody, err := json.Marshal(tc.art)
			assert.NoError(t, err)
			req, err := http.NewRequest(http.MethodPost, "/articles/edit", bytes.NewBuffer(reqBody))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			resp := httptest.NewRecorder()
			s.server.ServeHTTP(resp, req)
			assert.Equal(t, tc.wantCode, resp.Code)
			if resp.Code != http.StatusOK {
				return
			}
			var webRes Resule[int64]
			err = json.NewDecoder(resp.Body).Decode(&webRes)
			require.NoError(t, err)
			assert.Equal(t, tc.wantRes, webRes)
			tc.after(t)
		})
	}
}

type Article struct {
	Id      int64  `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type Resule[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"` // 因为any类型，在反序列化的时候，会出现问题，所以改成了泛型
}

func TestArticle(t *testing.T) {
	suite.Run(t, new(ArticleTestSuite))
}
