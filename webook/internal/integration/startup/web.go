// Author: Lutong.li
package startup

import (
	"github.com/AlexLi-Dev/webook/internal/web"
)

// InitHandlers 聚合所有的 Web Handler
func InitHandlers(
	userHandler *web.UserHandler,
	articleHandler *web.ArticleHandler, // ✅ 加上它
) []web.Handler {
	return []web.Handler{
		userHandler,
		articleHandler, // ✅ 放进切片
	}
}
