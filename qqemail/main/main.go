// Author: Lutong.li
package http_def

import (
	"crypto/tls"
	"log"
	"net/smtp"

	"github.com/jordan-wright/email"
)

//wfegtvaccjykciig 专用码
//func main() {
//	// 1. 创建连接（以 Gmail 为例，需使用应用专用密码，而非账号密码）
//	m, err := goemail.New(goemail.ConnectionDetails{
//		SmtpHost:     "smtp.gmail.com",
//		SmtpPort:     587,
//		SmtpUser:     "your_email@gmail.com",
//		SmtpPassword: "your_app_password", // 注意：Gmail 需使用 16 位应用专用密码[citation:14]
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// 2. 设置收件人、主题、内容
//	m.SetTo([]string{"recipient@example.com"})
//	m.SetSubject("测试邮件")
//	m.SetSender("your_email@gmail.com")
//	m.SetContent(goemail.Content{
//		Type:    goemail.ContentHTML,
//		Content: "<h1>Hello</h1><p>这是一封测试邮件。</p>",
//	})
//
//	// 3. 发送
//	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
//	defer cancel()
//	if err := m.Send(ctx, 10); err != nil {
//		log.Fatal(err)
//	}
//	log.Println("邮件发送成功")
//}

func main() {
	fromEmail := "2119084416@qq.com"
	authCode := "wfegtvaccjykciig"

	auth := smtp.PlainAuth("", fromEmail, authCode, "smtp.qq.com")

	em := email.NewEmail()
	em.From = fromEmail
	em.To = []string{"840595660@qq.com"}
	em.Subject = "webook登陆验证码"
	em.Text = []byte("验证码:6666,请及时输入，3分钟内过期")

	// 465 端口 + 显式 TLS
	err := em.SendWithTLS("smtp.qq.com:465", auth, &tls.Config{ServerName: "smtp.qq.com"})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("发送成功")
}
