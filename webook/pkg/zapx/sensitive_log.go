// Author: Lutong.li
package zapx

import (
	"strings"

	"go.uber.org/zap/zapcore"
)

type MyCore struct {
	zapcore.Core
}

func (c MyCore) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	for _, field := range fields {
		if field.Key == "phone" {
			middleFournumber := field.String[3:7]
			field.String = strings.Replace(field.String, middleFournumber, "****", 1)

		}
	}
	return c.Core.Write(entry, fields)
}
