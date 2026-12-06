// Author: Lutong.li
package wrapper

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func WrapBody[T any](fn func(ctx *gin.Context, req T) (Result, error)) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req T
		if err := ctx.ShouldBind(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// 下半段的业务逻辑
		// 我的业务逻辑可能要操作ctx
		// 你要读取HTTP HEADER
		res, err := fn(ctx, req)
		if err != nil {
			// 记录一下日志之类的
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, res)
	}
}

type Result struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}
