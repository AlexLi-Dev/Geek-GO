// Author: Lutong.li
package Response

/*
0	成功
10000–19999	通用/系统错误
20000–29999	用户/认证模块
30000–39999	短信模块
40000–49999	业务/订单模块
*/
const (
	CodeSuccess      = 0
	CodeInvalidParam = 10001 // 参数错误
	CodeServerError  = 10002 // 服务端错误

	CodePhoneInvalid       = 30001 // 手机号格式错误
	CodeSMSSendTooFrequent = 30002 // 发送过于频繁
	CodeSMSSendFailed      = 30003 // 短信发送失败
	CodeSMSCodeExpired     = 30004 // 验证码已过期
	CodeSMSCodeWrong       = 30005 // 验证码错误
)

// 1. 定义错误码类型 + 文案表
type Code int

type Error struct {
	Code Code   `json:"code"`
	Msg  string `json:"msg"`
}

var messages = map[Code]string{
	CodeSuccess:            "success",
	CodeInvalidParam:       "参数错误",
	CodePhoneInvalid:       "手机号格式错误",
	CodeSMSSendTooFrequent: "发送过于频繁，请稍后再试",
	CodeSMSCodeExpired:     "验证码已过期",
	CodeSMSCodeWrong:       "验证码错误",
}

func (c Code) Msg() string {
	if m, ok := messages[c]; ok {
		return m
	}
	return "未知错误"
}

func (c Code) Error() *Error {
	return &Error{Code: c, Msg: c.Msg()}
}
