// Author: Lutong.li
package web

import (
	"net/http"

	"github.com/AlexLi-Dev/webook/internal/Response"
	"github.com/gin-gonic/gin"
)
import "github.com/AlexLi-Dev/webook/internal/service/oauth2/wechat"

type OAuth2WechatHandler struct {
	svc wechat.Service
	jwtHandler
}

func NewOAuth2WechatHandler(svc wechat.Service) *OAuth2WechatHandler {
	return &OAuth2WechatHandler{
		svc: svc,
	}
}

func (h *OAuth2WechatHandler) RegisterRoutes(server *gin.Engine) {
	g := server.Group("/oauth2/wechat")
	g.GET("/authurl", h.AuthUrl)
	g.Any("callback", h.Callback)
	return
}

func (h *OAuth2WechatHandler) AuthUrl(ctx *gin.Context) {
	url, err := h.svc.AuthUrl(ctx)
	if err != nil {
		ctx.JSON(http.StatusOK, Response.Result{
			Code: 5,
			Msg:  "构造扫码登陆URL失败",
			Data: nil,
		})
		return
	}
	ctx.JSON(http.StatusOK, Response.Result{
		Code: Response.CodeSuccess,
		Msg:  url,
		Data: nil,
	})
	return
}

func (h *OAuth2WechatHandler) Callback(ctx *gin.Context) {}

// 另外一种统一的处理方法
//type OAuth2Wechat struct {
//	wedchatOAuth2Service
//}
//
//func NewOAuth2Wechat() *OAuth2Wechat {}
//
//func (h *OAuth2Wechat) RegisterRoutes(server *gin.Engine) {
//	g := server.Group("/oauth2")
//	g.GET("/:platform/authurl", h.AuthUrl)
//	g.Any("/:platform/callback", h.Callback)
//	return
//}
//
//func (h *OAuth2Wechat) AuthUrl(ctx *gin.Context) {
//	platform := ctx.Param("platform")
//	switch platform {
//	case "qq":
//		h.wechatService.AuthUrl
//	}
//
//	/*
//		或者这种
//		svc := h.svcs[platform]
//	*/
//}
//
//func (h *OAuth2Wechat) Callback(ctx *gin.Context) {}
