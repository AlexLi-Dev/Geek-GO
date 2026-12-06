// Author: Lutong.li
package web

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/AlexLi-Dev/webook/internal/Response"
	"github.com/AlexLi-Dev/webook/internal/domain"
	"github.com/AlexLi-Dev/webook/internal/repository/cache"
	"github.com/AlexLi-Dev/webook/internal/service"
	ijwt "github.com/AlexLi-Dev/webook/internal/web/jwt"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const ()

var _ Handler = (*UserHandler)(nil)

// UserHandler 定义用户有关的路由
type UserHandler struct {
	emailExp    *regexp.Regexp
	passwordExp *regexp.Regexp
	svc         service.UserServiceInterface
	smssvc      service.CodeServiceInterface
	ijwt.Handler
}

func NewUserHandler(svc service.UserServiceInterface, smssvc service.CodeServiceInterface, hdl ijwt.Handler) *UserHandler {
	emailexp := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	passwdexp := regexp.MustCompile(`^.{6,20}$`)
	return &UserHandler{
		emailExp:    emailexp,
		passwordExp: passwdexp,
		svc:         svc,
		smssvc:      smssvc,
		Handler:     hdl,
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
		c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "注册失败: " + err.Error()})
		return
	}

	//"3390013662@qq.com"
	//err := u.smssvc.Send(c, "youyou", "login", "840595660@qq.com")
	//if err != nil {
	//	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": errors.New("验证码发送失败").Error()})
	//	return
	//}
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
	if err := u.SetLoginToken(c, user.ID); err != nil {
		c.JSON(http.StatusOK, gin.H{"error": "系统错误,设置token错误"})
		return
	}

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

//func (u *UserHandler) SetJWTToken(c *gin.Context, userid int64) error {
//	claims := UserClaims{
//		RegisteredClaims: jwt.RegisteredClaims{
//			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Minute)),
//		},
//		Uid:       userid,
//		UserAgent: c.Request.UserAgent(),
//	}
//	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
//	//JWT 的签名和内容绑死，改了内容就必须重新签名，不能只改 exp 字段。
//	tokenStr, err := token.SignedString([]byte("OZxaVdAi3yP0sRLbtMoWOONXf43XddQp"))
//	if err != nil {
//		return err
//	}
//	c.Header("x-jwt-token", tokenStr)
//	c.Header("Authorization", "Bearer "+tokenStr)
//	return err
//}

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

func (u *UserHandler) LogoutJWT(c *gin.Context) {
	err := u.ClearToken(c)
	if err != nil {
		c.JSON(http.StatusOK, Response.Result{Code: 5, Msg: "系统错误"})
		return
	}
	c.JSON(http.StatusOK, Response.Result{Msg: "退出登录成功"})
	return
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
	user, ok := c.MustGet("claims").(ijwt.UserClaims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
		return
	}

	// 校验生日
	birthday, err := time.Parse(time.DateOnly, req.Birthday)
	if err != nil {
		//ctx.String(http.StatusOK, "系统错误")
		c.String(http.StatusOK, "生日格式不对")
		return
	}
	userinfo := domain.User{
		ID:       user.Uid,
		Nickname: req.Nickname,
		Birthday: birthday,
		AboutMe:  req.AboutMe,
	}

	// todo 这里后续还需要改造
	err = u.svc.Edit(c, userinfo)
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
	user, ok := c.MustGet("claims").(ijwt.UserClaims)

	if !ok {
		// 这里可以增加一个监控
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "系统错误"})
		return
	}
	userinfo, err := u.svc.FindById(c.Request.Context(), user.Uid)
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
		Birthday: userinfo.Birthday.Format(time.DateOnly),
		AboutMe:  userinfo.AboutMe,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "个人信息页面",
		"user":    person,
	})
}

func (u *UserHandler) SendLoginSMSCode(c *gin.Context) {
	const biz = "login"
	type Req struct {
		Phone string `json:"phone"`
	}
	var req Req
	if c.ShouldBindBodyWithJSON(&req) != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "系统错误",
		})
		return
	}

	username := req.Phone
	phone := req.Phone
	err := u.smssvc.Send(c, username, biz, phone)
	if err != nil {
		switch {
		case errors.Is(err, cache.ErrCodeSendTooMany):
			// 如果触发了频率限制
			Response.Fail(c, &Response.Error{
				Code: http.StatusTooManyRequests, // 或者用你项目里定义的具体业务错误码
				Msg:  "发送太频繁，请稍后再试",
			})
		case errors.Is(err, cache.ErrCodeExpired):
			// 验证码已过期
			Response.Fail(c, &Response.Error{
				Code: http.StatusBadRequest,
				Msg:  "验证码已过期",
			})
		default:
			// 其他未识别的系统错误
			Response.Fail(c, &Response.Error{
				Code: http.StatusInternalServerError,
				Msg:  "发送失败，请稍后重试",
			})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "验证码已发送"})
	return
}

func (u *UserHandler) LoginSMS(c *gin.Context) {
	type Req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	var req Req
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		Response.Fail(c, &Response.Error{Code: 2111111, Msg: "解析不成功"})
		return
	}
	ok, err := u.smssvc.Verify(c, "login", req.Phone, req.Code)
	if err != nil {
		Response.Fail(c, &Response.Error{
			Code: 211111,
			Msg:  err.Error(),
		})
		return
	}
	if !ok {
		Response.Fail(c, &Response.Error{
			Code: 211111,
			Msg:  "验证码错误",
		})
		return
	}
	// 由于我主要是靠email验证，如果是手机号码，那就是findbyphone
	var user domain.User
	// 有没有可能，咱这个手机号码，是一个新用户呢？todo 需要增加情况
	//user, err = u.svc.FindByEmail(c.Request.Context(), req.Phone)
	user, err = u.svc.FindOrCreate(c, req.Phone)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}

	if err = u.SetLoginToken(c, user.ID); err != nil {
		// 记录日志
		Response.Fail(c, &Response.Error{Code: 5, Msg: "签发 Token 失败"})
		return
	}

	log.Println("验证码校验成功")
	Response.OK(c, gin.H{
		"message": "登录成功",
		"user": gin.H{
			"id":       user.ID,
			"email":    user.Email,
			"nickname": user.Nickname,
		},
	})
	return
}

func (u *UserHandler) RefreshToken(c *gin.Context) {
	refreshToken := ExtractToken(c)
	var rc RefreshClaims
	token, err := jwt.ParseWithClaims(refreshToken, &rc, func(token *jwt.Token) (interface{}, error) {
		return ijwt.RCJWTKey, nil
	})
	if err != nil || !token.Valid {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	err = u.CheckSession(c, rc.Ssid)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusOK, Response.Result{
			Code: http.StatusUnauthorized,
			Msg:  "redis or token 有问题",
		})
		return
	}

	// 搞个新的access token
	err = u.SetJWTToken(c, rc.Uid, rc.Ssid)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	}
	c.JSON(http.StatusOK, Response.Result{
		Code: http.StatusOK,
		Msg:  "Ok",
	})
}

func (u *UserHandler) RegisterRoutes(server *gin.Engine) {
	ug := server.Group("/users")
	ug.POST("/signup", u.SignUp)
	//ug.POST("/login", u.Login)
	ug.POST("/login", u.LoginJWT)
	ug.POST("/edit", u.Edit)
	ug.GET("/profile", u.Profile)
	ug.POST("/login_sms/code/send", u.SendLoginSMSCode)
	ug.POST("login_sms", u.LoginSMS)
	ug.POST("/refresh_token", u.RefreshToken)
	ug.GET("/logout", u.Logout)
}

//type UserClaims struct {
//	jwt.RegisteredClaims
//	//声明自己要放入的信息
//	Uid int64
//	//自己可以随便加，但是不要放敏感数据
//
//	//浏览器标识，用作安全类检查
//	UserAgent string
//}
