// Author: Lutong.li
package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type jwtHandler struct {
	atkey []byte // access_token key
	rtkey []byte //refresh_token key
	rdb   redis.Cmdable
}

func NewJwtHandler(rdb redis.Cmdable) *jwtHandler {
	return &jwtHandler{
		atkey: []byte("OZxaVdAi3yP0sRLbtMoWOONXf43XddQp"),
		rtkey: []byte("vg40Smhq~(3d7sV*8skAhLW$wL&l*nSt"),
		rdb:   rdb}
}

type UserClaims struct {
	jwt.RegisteredClaims
	//声明自己要放入的信息
	Uid int64
	//自己可以随便加，但是不要放敏感数据

	//浏览器标识，用作安全类检查
	UserAgent string
	Ssid      string
}

func (h jwtHandler) SetJWTToken(c *gin.Context, userid int64, ssid string) error {
	claims := UserClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Minute)),
		},
		Ssid:      ssid,
		Uid:       userid,
		UserAgent: c.Request.UserAgent(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	//JWT 的签名和内容绑死，改了内容就必须重新签名，不能只改 exp 字段。
	tokenStr, err := token.SignedString(h.atkey)
	if err != nil {
		return err
	}
	c.Header("x-jwt-token", tokenStr)
	c.Header("Authorization", "Bearer "+tokenStr)
	return err
}

type RefreshClaims struct {
	Uid int64
	jwt.RegisteredClaims
	Ssid string
}

func (h jwtHandler) setRefreshToken(c *gin.Context, uid int64, ssid string) error {
	rc := RefreshClaims{
		Uid:  uid,
		Ssid: ssid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, rc)
	//JWT 的签名和内容绑死，改了内容就必须重新签名，不能只改 exp 字段。
	RefreshToken, err := token.SignedString(h.rtkey)
	if err != nil {
		return err
	}
	c.Header("x-refresh-token", RefreshToken)

	return err
}

func ExtractToken(ctx *gin.Context) string {
	tokenHeader := ctx.GetHeader("Authorization")

	segs := strings.Split(tokenHeader, " ")
	if len(segs) != 2 {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return ""
	}
	return segs[1]

}

func (h jwtHandler) setLoginToken(c *gin.Context, uid int64) error {
	ssid := uuid.New().String()
	err := h.SetJWTToken(c, uid, ssid)
	if err != nil {
		return err
	}
	err = h.setRefreshToken(c, uid, ssid)
	return err

}
