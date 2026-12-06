// Author: Lutong.li
package logger

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type MiddleWareBuilder struct {
	allowReqBody  bool
	allowRespBody bool
	loggerFunc    func(ctx context.Context, al *Accesslog)
}

func NewMiddleWareBuilder(fn func(ctx context.Context, al *Accesslog)) *MiddleWareBuilder {
	return &MiddleWareBuilder{
		loggerFunc: fn,
	}
}

func (b *MiddleWareBuilder) AllowReqBody() *MiddleWareBuilder {
	b.allowReqBody = true
	return b
}

func (b *MiddleWareBuilder) AllowRespBody() *MiddleWareBuilder {
	b.allowRespBody = true
	return b
}

func (b *MiddleWareBuilder) Build() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		const maxSize = 1 << 20
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)
		url := c.Request.URL.String()

		if len(url) > 1024 {
			url = url[:1024]
		}

		al := &Accesslog{
			Method: c.Request.Method,
			Url:    url,
		}
		c.Writer = &responseWriter{al: al, ResponseWriter: c.Writer}

		if b.allowReqBody && c.Request.Body != nil {
			//body, _ := io.ReadAll(c.Request.Body)
			body, _ := c.GetRawData()
			al.ReqBody = string(body)
			// 还原 body
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

		}

		if b.allowRespBody {
			c.Writer = &responseWriter{al: al, ResponseWriter: c.Writer}
		}

		defer func() {
			al.Duration = time.Since(start).String()
			b.loggerFunc(c, al)
		}()
		// 执行后续业务逻辑
		c.Next()

	}
}

type Accesslog struct {
	Method   string `json:"method"` // 请求方法
	Url      string `json:"url"`    //请求域名
	Duration string `json:"duration"`
	ReqBody  string `json:"reqBody"`
	RespBody string `json:"respBody"`
	status   int
}

// maxCapture 限制 RespBody 捕获的最大字节数，防止大响应（文件下载、流式）占满内存
const maxCapture = 4096

type responseWriter struct {
	al *Accesslog
	gin.ResponseWriter
}

func (w *responseWriter) WriteHeader(statusCode int) {
	if w.al.status == 0 { // 0 表示尚未写入，用第一次的真实状态码
		w.al.status = statusCode
	}
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *responseWriter) Write(data []byte) (n int, err error) {
	w.capture(data)
	return w.ResponseWriter.Write(data)
}

func (w *responseWriter) WriteString(data string) (n int, err error) {
	return w.Write([]byte(data))
}

// capture 追加数据到 RespBody，超过 maxCapture 则截断并标记
func (w *responseWriter) capture(data []byte) {
	if len(w.al.RespBody) >= maxCapture {
		return
	}
	remain := maxCapture - len(w.al.RespBody)
	if len(data) > remain {
		w.al.RespBody += string(data[:remain]) + "...[truncated]"
	} else {
		w.al.RespBody += string(data)
	}
}
