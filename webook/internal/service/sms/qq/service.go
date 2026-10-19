package qq

import (
	"bytes"
	"context"
	"crypto/tls"
	"embed"
	"fmt"
	"html/template"
	"net/smtp"
	"sync"

	"github.com/AlexLi-Dev/webook/internal/service/sms"
	"github.com/jordan-wright/email"
)

//go:embed templates/*.html
var templateFS embed.FS

type Service struct {
	fromEmail string
	authCode  string
	templates sync.Map
}

// 依赖注入 start -----
type Config struct {
	FromEmail string
	AuthCode  string
}

// 让构造函数接收这个结构体
func NewEmailService(cfg Config) *Service {
	return &Service{
		fromEmail: cfg.FromEmail,
		authCode:  cfg.AuthCode,
	}
}

// 依赖注入 end -----

//func NewEmailService(fromEmail string, authCode string) *Service {
//	return &Service{
//		fromEmail: fromEmail,
//		authCode:  authCode,
//	}
//}

// getTemplate 从 embed.FS 中加载并缓存模板
func (s *Service) getTemplate(filename string) (*template.Template, error) {
	// 1. 先看缓存里有没有
	if v, ok := s.templates.Load(filename); ok {
		return v.(*template.Template), nil
	}

	// 2. 从 embed 中解析
	// 注意：这里的路径需要和 //go:embed 的相对路径对应，也就是 templates/filename
	tmpl, err := template.ParseFS(templateFS, "templates/"+filename)
	if err != nil {
		return nil, fmt.Errorf("解析模板 %s 失败: %w", filename, err)
	}

	// 3. 存入缓存
	s.templates.Store(filename, tmpl)
	return tmpl, nil
}

func (s *Service) Send(ctx context.Context, req sms.SendReq) error {
	// 调用 getTemplate，此时不再需要加 templates/ 前缀，因为 getTemplate 里已经拼了
	tmpl, err := s.getTemplate(req.TplPath)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, req.Data); err != nil {
		return fmt.Errorf("渲染模板失败: %w", err)
	}

	auth := smtp.PlainAuth("", s.fromEmail, s.authCode, "smtp.qq.com")
	for _, to := range req.To {
		em := email.NewEmail()
		em.From = s.fromEmail
		em.To = []string{to}
		em.Subject = req.Subject
		em.HTML = buf.Bytes()

		if err := em.SendWithTLS("smtp.qq.com:465", auth, &tls.Config{ServerName: "smtp.qq.com"}); err != nil {
			return fmt.Errorf("发送到 %s 失败: %w", to, err)
		}
	}
	return nil
}
