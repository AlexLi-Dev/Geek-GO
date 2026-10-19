// Author: Lutong.li
package main

import (
	"bytes"
	"crypto/tls"
	"html/template"
	"log"
	"net/smtp"

	"github.com/jordan-wright/email"
)

// wfegtvaccjykciig 专用码
const emailTemplate = `
<!DOCTYPE html>
<html>
<body style="margin: 0; padding: 0; background-color: #f5f5f5; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Arial, sans-serif;">
	<table width="100%" cellpadding="0" cellspacing="0" style="background-color: #f5f5f5; padding: 40px 0;">
		<tr>
			<td align="center">
				<table width="500" cellpadding="0" cellspacing="0" style="background-color: #ffffff; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 8px rgba(0,0,0,0.08);">
					<tr>
						<td style="background-color: #4a90d9; padding: 24px 30px;">
							<h1 style="margin: 0; color: #ffffff; font-size: 20px; font-weight: 600;">验证码通知</h1>
						</td>
					</tr>
					<tr>
						<td style="padding: 30px;">
							<!-- ✅ 加用户名 -->
							<p style="margin: 0 0 20px 0; color: #333333; font-size: 15px; line-height: 1.6;">
								您好，<strong>{{.Name}}</strong>！您正在进行登陆验证，本次验证码为：
							</p>
							<div style="text-align: center; margin: 30px 0;">
								<span style="display: inline-block; background-color: #f0f7ff; border: 2px dashed #4a90d9; border-radius: 6px; padding: 16px 40px; font-size: 32px; font-weight: 700; letter-spacing: 8px; color: #4a90d9; font-family: 'Courier New', monospace;">
									{{.Code}}
								</span>
							</div>
							<p style="margin: 20px 0 0 0; color: #e74c3c; font-size: 14px; text-align: center;">
								该验证码 <strong>{{.Expire}} 分钟</strong>内有效，请及时输入。
							</p>
							<hr style="border: none; border-top: 1px solid #eeeeee; margin: 30px 0 20px 0;">
							<p style="margin: 0; color: #999999; font-size: 12px; line-height: 1.6;">
								如果这不是您本人的操作，请忽略此邮件，您的账号仍然安全。
							</p>
						</td>
					</tr>
					<tr>
						<td style="background-color: #fafafa; padding: 16px 30px; text-align: center;">
							<p style="margin: 0; color: #aaaaaa; font-size: 11px;">
								此邮件由系统自动发送，请勿直接回复。
							</p>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>
`

func main() {
	fromEmail := "2119084416@qq.com"
	authCode := "wfegtvaccjykciig"
	toEmail := "2891531498@qq.com"
	userName := "谢女士" // ← 从数据库或请求里拿
	code := "6666"    // ← 动态生成
	expire := 3

	// 1. 解析模板
	tmpl, err := template.New("email").Parse(emailTemplate)
	if err != nil {
		log.Fatal("模板解析失败:", err)
	}

	// 2. 执行模板，传入数据
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, map[string]interface{}{
		"Name":   userName,
		"Code":   code,
		"Expire": expire,
	})
	if err != nil {
		log.Fatal("模板执行失败:", err)
	}

	// 3. 发送邮件
	auth := smtp.PlainAuth("", fromEmail, authCode, "smtp.qq.com")

	em := email.NewEmail()
	em.From = fromEmail
	em.To = []string{toEmail}
	em.Subject = "您的验证码"
	em.Text = []byte("您好，" + userName + "！您的验证码是：" + code + "，" + "3 分钟内有效。")
	em.HTML = buf.Bytes() // ← 用渲染后的 HTML

	err = em.SendWithTLS("smtp.qq.com:465", auth, &tls.Config{ServerName: "smtp.qq.com"})
	if err != nil {
		log.Fatal("发送失败:", err)
	}
	log.Println("发送成功")
}
