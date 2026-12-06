// Author: Lutong.li
package errs

// 用户模块
const (
	UserInputValid        = 401001 // 用户模块输入错误，这是一个含糊的错误
	UserInvalidOrPassword = 401002 // 用户不存在或者密码错误，这个你要小心

)

var (
	// 这个东西是给你debug用的，不是给c端用户的
	UserInputValidV1 = Code{Number: 401001, Msg: "用户模块输入错误，这是一个含糊的错误"}
)

// 国际化
var (
	// 这个东西是给你debug用的，不是给c端用户的
	UserInputValidV2 = I8lCode{Number: 401001, Msg: map[string]string{"china": "用户模块输入错误", "en": "invalid user input"}}
)

type Code struct {
	Number int
	Msg    string
}

type I8lCode struct {
	Number int
	Msg    map[string]string
}
