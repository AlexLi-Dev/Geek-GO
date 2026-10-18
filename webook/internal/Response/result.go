// Author: Lutong.li
package Response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Result struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Result{Code: 0, Msg: "success", Data: data})
}

func Fail(c *gin.Context, e *Error) {
	c.JSON(http.StatusOK, Result{Code: int(e.Code), Msg: e.Msg})
}

/*		使用方式

response.Fail(c, response.CodeInvalidParam.NewError())

response.OK(c, nil)

返回格式如下：
{"code":0,"msg":"success","data":null}
{"code":30001,"msg":"手机号格式错误","data":null}


*/
