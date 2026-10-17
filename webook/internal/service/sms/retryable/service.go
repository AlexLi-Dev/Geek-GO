// Author: Lutong.li
package retryable

import (
	"context"
	"log"
	"time"

	"github.com/AlexLi-Dev/webook/internal/service/sms"
)

type Service struct {
	svc      sms.Servicev2 // 接口不能加*（指针）
	retryCnt int           //重试次数
}

func (s *Service) Send(ctx context.Context, req sms.SendReq) error {
	var err error
	// 使用局部变量做循环控制
	for i := 0; i < s.retryCnt; i++ {
		err = s.svc.Send(ctx, req)
		if err == nil {
			return nil // 成功直接返回
		}

		// 记录日志
		log.Printf("第 %d 次发送失败: %v, 准备重试", i+1, err)

		// 重试之间加入短时间的退避，避免并发瞬间把第三方接口打挂
		select {
		case <-time.After(time.Second * 1): // 等待 1 秒
			// 继续重试
		case <-ctx.Done(): // 如果外层请求被取消或超时了，立即终止
			return ctx.Err()
		}
	}

	// 循环结束，返回最后一次的错误
	return err
}
