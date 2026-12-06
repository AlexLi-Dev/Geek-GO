// Author: Lutong.li
package web

import (
	"fmt"
	"net/http"

	"github.com/AlexLi-Dev/webook/internal/Response"
	"github.com/AlexLi-Dev/webook/internal/domain"
	"github.com/AlexLi-Dev/webook/internal/service"
	ijwt "github.com/AlexLi-Dev/webook/internal/web/jwt"
	"github.com/AlexLi-Dev/webook/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var _ Handler = (*ArticleHandler)(nil)

type ArticleHandler struct {
	svc service.ArticleService
	l   logger.LoggerV1
}

func NewArticleHandler(svc service.ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc,
		l: logger.NewZapLogger(zap.NewNop())}
}

func (h *ArticleHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/articles")
	g.POST("/edit", h.Edit)
	g.POST("/publish", h.Publish)
	g.GET()
}

func (h *ArticleHandler) Edit(c *gin.Context) {
	type Req struct {
		Id      int64  `json:"id"`
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	var req Req
	if err := c.ShouldBind(&req); err != nil {
		return
	}

	// todo 检测输入

	user, ok := c.MustGet("claims").(ijwt.UserClaims)
	if !ok {
		c.String(http.StatusOK, "系统错误")
		h.l.Error("未发现用户的session信息")
		return
	}
	id, err := h.svc.Save(c.Request.Context(), domain.Article{
		Id:      req.Id,
		Title:   req.Title,
		Content: req.Content,
		Author: domain.Author{
			Id: user.Uid,
		},
	})
	fmt.Println(err)
	if err != nil {
		c.JSON(http.StatusOK, Response.Result{
			Code: 5,
			Msg:  "系统错误",
		})
		h.l.Error("保存失败", logger.Error(err))
		return
	}
	c.JSON(http.StatusOK, Response.Result{
		Code: 0,
		Data: id,
		Msg:  "OK",
	})
	return
}

func (h *ArticleHandler) Publish(c *gin.Context) {

}
