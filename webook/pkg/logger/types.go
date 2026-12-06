// Author: Lutong.li
package logger

type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

func LoggerExample() {
	var l Logger
	phone := "152xxxx1234"
	l.Info("用户未注册，手机号码是 %s", phone)
}

type LoggerV1 interface {
	Debug(msg string, args ...Field)
	Info(msg string, args ...Field)
	Warn(msg string, args ...Field)
	Error(msg string, args ...Field)
}

type Field struct {
	key   string
	Value any
}

func LoggerV1Example() {
	var l LoggerV1
	phone := "152xxxx1234"
	l.Info("用户未注册，手机号码是 %s", Field{
		key:   "phone",
		Value: phone,
	})
}

type LoggerV2 interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

func LoggerV2Example() {
	var l LoggerV2
	phone := "152xxxx1234"
	l.Info("用户未注册，手机号码是", "phone", phone)
}
