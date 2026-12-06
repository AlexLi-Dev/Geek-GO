// Author: Lutong.li
package saramax

import (
	"context"
	"encoding/json"
	"time"

	"github.com/AlexLi-Dev/webook/pkg/logger"
	"github.com/IBM/sarama"
)

type BatchConsumerHandlerv2[T any] struct {
	l         logger.Logger
	fn        func(msg []*sarama.ConsumerMessage, ts []T) error
	batchSize int32
	timeout   time.Duration
}

func (b *BatchConsumerHandlerv2[T]) Setup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (b *BatchConsumerHandlerv2[T]) Cleanup(session sarama.ConsumerGroupSession) error {
	return nil
}

func (b *BatchConsumerHandlerv2[T]) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	msgsCh := claim.Messages()
	for {
		msgs, ts, last, closed := b.collectBatch(msgsCh)
		if len(msgs) > 0 {
			if err := b.fn(msgs, ts); err != nil {
				b.l.Error("批次处理失败", logger.Error(err))
				// 根据策略：return err / 重试 / 不 mark
				// 不 mark 则下次重来
				continue
			}
			session.MarkMessage(last, "")
		}
		if closed {
			return nil
		}
	}
}

func (b *BatchConsumerHandlerv2[T]) collectBatch(msgsCh <-chan *sarama.ConsumerMessage) (
	msgs []*sarama.ConsumerMessage, ts []T, last *sarama.ConsumerMessage, closed bool) {
	ctx, cancel := context.WithTimeout(context.Background(), b.timeout)
	defer cancel()
	msgs = make([]*sarama.ConsumerMessage, 0, b.batchSize)
	ts = make([]T, 0, b.batchSize)

	for i := int32(0); i < b.batchSize; i++ {
		select {
		case <-ctx.Done():
			return msgs, ts, last, false // 超时，返回已攒的
		case msg, ok := <-msgsCh:
			if !ok {
				return msgs, ts, last, true // 通道关闭
			}
			last = msg
			msgs = append(msgs, msg)
			var t T
			if err := json.Unmarshal(msg.Value, &t); err != nil {
				b.l.Error("反序列化消息失败", logger.Error(err),
					logger.String("topic", msg.Topic),
					logger.String("msg", string(msg.Value)),
					logger.Int32("partion", msg.Partition),
					logger.Int64("offset", msg.Offset))
				// 失败消息单独处理，不加入 ts
				continue
			}
			ts = append(ts, t)
		}
	}
	return msgs, ts, last, false
}
