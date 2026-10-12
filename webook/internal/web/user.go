// Author: Lutong.li
package web

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

const ()

// UserHandler 定义用户有关的路由
type UserHandler struct {
	emailExp *regexp.Regexp
}

func NewUserHandler() *UserHandler {
	emailexp := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return &UserHandler{
		emailExp: emailexp,
	}
}

func (h *UserHandler) SignUp(c *gin.Context) {
	type SignUpReq struct {
		Email           string `json:"email" binding:"required"`
		Password        string `json:"password" binding:"required,min=3"`
		ConfirmPassword string `json:"confirm_password" binding:"required,min=3"`
	}
	var req SignUpReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 二次校验邮箱（第一次校验在前端）
	if ok := h.emailExp.MatchString(req.Email); !ok {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid email address"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": "注册成功",
		"user":    req,
	})

	//数据库操作
	return

}
func (h *UserHandler) Login(c *gin.Context)   {}
func (h *UserHandler) Edit(c *gin.Context)    {}
func (h *UserHandler) Profile(c *gin.Context) {}

func (c *UserHandler) RegisterRoutes(server *gin.Engine) {
	ug := server.Group("/users")
	ug.POST("/signup", c.SignUp)
	ug.POST("/login", c.Login)
	ug.POST("/edit", c.Edit)
	ug.GET("/profile", c.Profile)
}
