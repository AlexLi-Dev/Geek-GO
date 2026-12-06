// Author: Lutong.li
// 暂未使用
package wechat

import (
	"fmt"

	"github.com/gin-gonic/gin"
	uuidshort "github.com/lithammer/shortuuid/v4"
)

type Service interface {
	AuthUrl(ctx *gin.Context) (string, error)
	Callback(ctx *gin.Context) (string, error)
}

type service struct {
	appId string
}

func NewService(appid string) Service {
	return &service{
		appId: appid,
	}
}

func (s *service) AuthUrl(ctx *gin.Context) (string, error) {
	const urlPattern = "http://open asdasdadasdfasdfasdf 微信认证的那个地址"
	redirectUrl := "https://tgtinking.cn" //提前注册好的
	state := uuidshort.New()
	return fmt.Sprintf(urlPattern, redirectUrl, state), nil
}

func (s *service) Callback(ctx *gin.Context) (string, error) {
	//TODO implement me
	panic("implement me")
}
