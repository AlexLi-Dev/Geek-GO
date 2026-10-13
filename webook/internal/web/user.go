// Author: Lutong.li
package web

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/AlexLi-Dev/Go_Basics/webook/internal/domain"
	"github.com/AlexLi-Dev/Go_Basics/webook/internal/service"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

const ()

// UserHandler 定义用户有关的路由
type UserHandler struct {
	emailExp    *regexp.Regexp
	passwordExp *regexp.Regexp
	svc         *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	emailexp := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	passwdexp := regexp.MustCompile(`^.{6,20}$`)
	return &UserHandler{
		emailExp:    emailexp,
		passwordExp: passwdexp,
		svc:         svc,
	}
}

func (u *UserHandler) SignUp(c *gin.Context) {
	type SignUpReq struct {
		Email           string `json:"email" binding:"required"`
		Password        string `json:"password" binding:"required,min=3"`
		ConfirmPassword string `json:"confirm_password" binding:"required,min=3"`
	}
	var req SignUpReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// 二次校验邮箱（第一次校验在前端）
	if ok := u.emailExp.MatchString(req.Email); !ok {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Invalid email address"})
		return
	}

	if req.Password != req.ConfirmPassword {
		c.JSON(http.StatusOK, gin.H{
			"message": "两次输入的密码不一致",
		})
		return
	}

	if !u.passwordExp.MatchString(req.Password) {
		c.JSON(http.StatusOK, gin.H{
			"success": "系统错误",
		})
		return
	}

	//数据库操作
	err := u.svc.SignUp(c, domain.User{Email: req.Email, Password: req.Password})
	if errors.Is(err, service.ErrUserDuplicateEmail) {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": "注册成功",
		"user":    req,
	})
	return

}
func (u *UserHandler) Login(c *gin.Context) {
	type LoginReq struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	type LoginResp struct {
		Token string `json:"token"`
	}
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// 二次校验邮箱（第一次校验在前端）
	if ok := u.emailExp.MatchString(req.Email); !ok {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "邮箱格式错误"})
		return
	}
	user, err := u.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": service.ErrUserNotFound.Error()})
			return
		}
		// 统一错误信息，防止枚举邮箱
		c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱或密码错误"})
		return
	}
	sess := sessions.Default(c) //默认获取第一个创建的session，没有就会创建
	sess.Set("userid", user.ID)
	sess.Save()
	//登陆成功
	c.JSON(http.StatusOK, gin.H{
		"user":    user,
		"message": "登陆成功",
	})
	return

}
func (u *UserHandler) Edit(c *gin.Context) {}
func (u *UserHandler) Profile(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "个人信息页面",
	})
}

func (u *UserHandler) RegisterRoutes(server *gin.Engine) {
	ug := server.Group("/users")
	ug.POST("/signup", u.SignUp)
	ug.POST("/login", u.Login)
	ug.POST("/edit", u.Edit)
	ug.GET("/profile", u.Profile)
}
