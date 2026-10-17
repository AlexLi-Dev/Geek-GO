// Author: Lutong.li
package web

import (
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/AlexLi-Dev/webook/internal/domain"
	"github.com/AlexLi-Dev/webook/internal/service"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const ()

// UserHandler 定义用户有关的路由
type UserHandler struct {
	emailExp    *regexp.Regexp
	passwordExp *regexp.Regexp
	svc         *service.UserService
	smssvc      *service.CodeService
}

func NewUserHandler(svc *service.UserService, smssvc *service.CodeService) *UserHandler {
	emailexp := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	passwdexp := regexp.MustCompile(`^.{6,20}$`)
	return &UserHandler{
		emailExp:    emailexp,
		passwordExp: passwdexp,
		svc:         svc,
		smssvc:      smssvc,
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
	//err := u.svc.SignUp(c, domain.User{Email: req.Email, Password: req.Password})
	//if errors.Is(err, service.ErrUserDuplicateEmail) {
	//	c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": err.Error()})
	//	return
	//}
	//if err != nil {
	//	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "注册失败: " + err.Error()})
	//	return
	//}

	//"3390013662@qq.com"
	err := u.smssvc.Send(c, "youyou", "login", "840595660@qq.com")
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": errors.New("验证码发送失败").Error()})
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
	sess.Options(sessions.Options{Secure: false, HttpOnly: true})
	sess.Save()
	//登陆成功
	c.JSON(http.StatusOK, gin.H{
		"user":    user,
		"message": "登陆成功",
	})
	return

}

func (u *UserHandler) LoginJWT(c *gin.Context) {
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
	//sess := sessions.Default(c) //默认获取第一个创建的session，没有就会创建
	//sess.Set("userid", user.ID)
	//sess.Options(sessions.Options{Secure: false, HttpOnly: true})
	//sess.Save()

	//生成一个jwt token
	claims := UserClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Minute)),
		},
		Uid:       user.ID,
		UserAgent: c.Request.UserAgent(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	//JWT 的签名和内容绑死，改了内容就必须重新签名，不能只改 exp 字段。
	tokenStr, err := token.SignedString([]byte("OZxaVdAi3yP0sRLbtMoWOONXf43XddQp"))
	if err != nil {
		c.String(http.StatusInternalServerError, "系统错误")
		return
	}
	c.Header("Authorization", "Bearer "+tokenStr)
	person := struct {
		Email    string
		Nickname string
	}{
		Email:    user.Email,
		Nickname: user.Nickname,
	}
	//登陆成功
	c.JSON(http.StatusOK, gin.H{
		"user":    person,
		"message": "登陆成功",
	})
	return

}

func (u *UserHandler) Logout(c *gin.Context) {
	sess := sessions.Default(c)
	sess.Clear() // 清空 Session 数据
	sess.Options(sessions.Options{
		Path:   "/",
		MaxAge: -1, // Cookie 立即过期
	})
	sess.Save()
	c.JSON(http.StatusOK, gin.H{"message": "退出登陆"})
}

func (u *UserHandler) Edit(c *gin.Context) {
	type EditReq struct {
		Nickname string `json:"nickname"`
		Birthday string `json:"birthday"`
		AboutMe  string `json:"about_me"`
	}
	var req EditReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ✅ userId 从 Session 取，不从请求体取
	sess := sessions.Default(c)
	userId := sess.Get("userid")
	if userId == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
		return
	}
	userinfo := domain.User{
		ID:       userId.(int64),
		Nickname: req.Nickname,
		Birthday: req.Birthday,
		AboutMe:  req.AboutMe,
	}

	// 调用 service 更新
	err := u.svc.Edit(c, userinfo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})

}
func (u *UserHandler) Profile(c *gin.Context) {
	//sess := sessions.Default(c)
	//userId, ok := sess.Get("userid").(int64)
	//if !ok {
	//	c.JSON(401, gin.H{"error": "未登录"})
	//	return
	//}
	userId, ok := c.Get("claims_userid")
	if !ok {
		// 这里可以增加一个监控
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "系统错误"})
		return
	}
	uId, ok := userId.(int64)
	if !ok {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "系统错误"})
		return
	}
	userinfo, err := u.svc.FindById(c.Request.Context(), uId)
	if err != nil {
		c.JSON(500, gin.H{"error": "查询失败"})
		return
	}
	person := struct {
		ID       int64  `json:"id"`
		Email    string `json:"email"`
		Nickname string `json:"nickname"`
		Birthday string `json:"birthday"`
		AboutMe  string `json:"about_me"`
	}{
		ID:       userinfo.ID,
		Email:    userinfo.Email,
		Nickname: userinfo.Nickname,
		Birthday: userinfo.Birthday,
		AboutMe:  userinfo.AboutMe,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "个人信息页面",
		"user":    person,
	})
}

func (u *UserHandler) RegisterRoutes(server *gin.Engine) {
	ug := server.Group("/users")
	ug.POST("/signup", u.SignUp)
	//ug.POST("/login", u.Login)
	ug.POST("/login", u.LoginJWT)
	ug.POST("/edit", u.Edit)
	ug.GET("/profile", u.Profile)
}

type UserClaims struct {
	jwt.RegisteredClaims
	//声明自己要放入的信息
	Uid int64
	//自己可以随便加，但是不要放敏感数据

	//浏览器标识，用作安全类检查
	UserAgent string
}
