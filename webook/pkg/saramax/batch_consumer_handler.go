// Author: Lutong.li
package saramax

import (
	"context"
	"encoding/json"
	"time"

	"github.com/AlexLi-Dev/webook/pkg/logger"
	"github.com/IBM/sarama"
)

type BatchConsumerHandler[T any] struct {
	l         logger.Logger
	fn        func(msg []*sarama.ConsumerMessage, ts []T) error
	batchSize int32
	timeout   time.Duration
}

func (b *BatchConsumerHandler[T]) Setup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (b *BatchConsumerHandler[T]) Cleanup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (b *BatchConsumerHandler[T]) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	msgsCh := claim.Messages()
	for {
		ctx, cancel := context.WithTimeout(context.Background(), b.timeout)
		var last *sarama.ConsumerMessage
		done := false
		msgs := make([]*sarama.ConsumerMessage, 0, b.batchSize)
		ts := make([]T, 0, b.batchSize)
		for i := int32(0); i < b.batchSize && !done; i++ {
			select {
			case <-ctx.Done():
				done = true
			case msg, ok := <-msgsCh:
				if !ok {
					cancel()
					//代表消费者关闭
					return nil
				}
				last = msg
				msgs = append(msgs, msg)
				var t T
				err := json.Unmarshal(msg.Value, &t)
				if err != nil {
					b.l.Error("反序列化失败", logger.Error(err),
						logger.String("topic", msg.Topic),
						logger.String("msg", string(msg.Value)),
						logger.Int32("partion", msg.Partition),
						logger.Int64("offset", msg.Offset))
					continue
				}
				msgs = append(msgs, msg)
				ts = append(ts, t)
			}
		}
		cancel()
		err := b.fn(msgs, ts)
		if err != nil {
			b.l.Error("调用业务批量接口失败", logger.Error(err))
			// 可以在这里将整个批次都记录下来
		}

		if last != nil {
			session.MarkMessage(last, "")
		}
	}
	return nil
}
