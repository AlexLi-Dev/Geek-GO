// Author: Lutong.li
package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

var addr = []string{"localhost:9092"}

func TestConsumer(t *testing.T) {
	cfg := sarama.NewConfig()
	consumer, err := sarama.NewConsumerGroup(addr,
		"test_consumer",
		cfg)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	err = consumer.Consume(ctx, []string{"test_topic"}, testConsumerGroupHandler{})
	require.NoError(t, err)
}

type testConsumerGroupHandler struct{}

func (t testConsumerGroupHandler) Setup(session sarama.ConsumerGroupSession) error {
	//Setup：在 rebalance 完成后、分区分配给你之后、ConsumeClaim 开始之前调用。此时你可以通过 session.Claims() 拿到本次分配到的所有 Topic/分区。
	log.Println("testConsumerGroupHandler.Setup")

	fmt.Println(session.Claims()) // topic的偏移量

	partions := session.Claims()["test_topic"]
	fmt.Println(partions)
	for _, partion := range partions {
		fmt.Println(partion)
		session.ResetOffset("test_topic", partion, sarama.OffsetOldest, "")
	}

	return nil
}

func (t testConsumerGroupHandler) Cleanup(session sarama.ConsumerGroupSession) error {
	//Cleanup：在 rebalance 开始前、ConsumeClaim 退出之后调用。用于释放资源、保存状态。
	log.Println("testConsumerGroupHandler.Cleanup")
	return nil
}

func (t testConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	log.Println("testConsumerGroupHandler.ConsumeClaim")
	// session 就是从建立连接到连接彻底断掉的那一段时间
	// claim.Messages() 是当前分区的消息通道
	// 注意：不要在这里再起 goroutine，外层已经是 goroutine 了

	/*
		ConsumerGroupClaim 是 Sarama 消费者组模型里，代表“当前消费者被分配到的某个 Topic 分区”的句柄。你实现 ConsumeClaim 方法时拿到的那个参数，就是它。
		它是什么
		当消费者组完成分区分配（rebalance）后，组内每个消费者会拿到一组 ConsumerGroupClaim。每个 Claim 对应一个具体的分区，你通过它来读取该分区的消息。
		关键点：ConsumeClaim 本身已经在独立的 goroutine 里运行了。Sarama 会为每个被分配的分区启动一个 goroutine 调用 ConsumeClaim，所以你不需要在里面再手动开 goroutine 去读消息，直接写循环就行。
	*/

	/*
		type ConsumerMessage struct {
			Headers        []*RecordHeader // only set if kafka is version 0.11+
			Timestamp      time.Time       // only set if kafka is version 0.10+, inner message timestamp
			BlockTimestamp time.Time       // only set if kafka is version 0.10+, outer (compressed) block timestamp

			Key, Value []byte
			Topic      string
			Partition  int32
			Offset     int64
		}
	*/

	for {
		select {
		case <-session.Context().Done():
			return nil
		case msg := <-claim.Messages():
			// 处理消息
			fmt.Printf("topic=%s partition=%d offset=%d value=%s\n",
				msg.Topic, msg.Partition, msg.Offset, string(msg.Value))
			var bizMsg MyBizMsg
			err := json.Unmarshal(msg.Value, &bizMsg)
			if err != nil {
				// 这是就是消息消费出错
				// 大多数时候就是重试z
			}
			fmt.Println("bizMsg", bizMsg.Name)

			// 标记已消费，配合自动提交
			session.MarkMessage(msg, "")
		}

		/*
			重试的三种策略
				1. 有限次原地重试 + 跳过（适合瞬时故障）
				2. 重试 Topic + 延迟队列（生产推荐）
				3. 暂停分区 + 延迟恢复（Kafka 原生 pause/resume）
			设计重试时的几个坑
				重试放大：下游故障时，大量消息同时重试会打爆下游。需要退避 + 抖动 + 限流。
				顺序性：原地重试保序但阻塞；转发到重试 Topic 不阻塞但乱序。业务要明确是否需要严格顺序。
				毒消息：某些消息无论重试多少次都失败（如格式错误）。必须有最大重试次数 + DLQ，否则无限重试拖垮分区。
				重复消费：重试 + rebalance + 手动提交时机不当，都会导致重复。消费逻辑要幂等（按消息唯一 ID 去重）。
				MarkMessage 时机：处理成功后再 mark；异步处理时不要在完成前 mark，否则失败的消息会被跳过。
		*/
	}
	return nil
}

// 批量提交，批量消费
func (t testConsumerGroupHandler) ConsumeClaimbatch(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	log.Println("testConsumerGroupHandler.ConsumeClaimbatch")
	msgs := claim.Messages()
	var last *sarama.ConsumerMessage
	const batchSize = 100
	for {
		var eg errgroup.Group
		for i := 0; i < batchSize; i++ {
			msg := <-msgs
			last = msg
			eg.Go(func() error {
				// 我在这里消费
				time.Sleep(time.Millisecond * 100)
				// 或者在这里重试
				log.Println(string(msg.Value))
				return nil
			})
		}
		err := eg.Wait()
		if err != nil {
			// 这里怎么处理
			// 	在这里处理
			// 记录日志
			// 后者在这里重试
			continue
		}
		session.MarkMessage(last, "") // 可以直接提交最后一个，或者就只有一个个提交，for循环

	}
}

// 批量提交，批量消费
func (t testConsumerGroupHandler) ConsumeClaimbatchv1(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	log.Println("testConsumerGroupHandler.ConsumeClaimbatch")
	msgs := claim.Messages()
	var last *sarama.ConsumerMessage
	const batchSize = 100
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		var eg errgroup.Group
		var done bool
		for i := 0; i < batchSize; i++ {
			select {
			case <-ctx.Done():
				// 超时
				done = true
			case msg := <-msgs:
				last = msg
				eg.Go(func() error {
					// 我在这里消费
					time.Sleep(time.Millisecond * 100)
					// 或者在这里重试
					log.Println(string(msg.Value))
					return nil
				})
			}
			if done {
				break
			}
		}
		cancel()
		/*
			ctx.Done() 通道立刻关闭，任何 <-ctx.Done() 的 goroutine 立即被唤醒。
			ctx.Err() 返回 context.Canceled（不是 DeadlineExceeded，因为是你主动取消，不是超时）。
			10 秒定时器被释放，不会等到 10 秒才触发，也没有资源泄漏。
			之后所有用这个 ctx 发起的请求、数据库操作、HTTP 调用，都会立即返回取消错误，不会继续执行。
		*/
		err := eg.Wait()
		if err != nil {
			// 这里怎么处理
			// 	在这里处理
			// 记录日志
			// 后者在这里重试
			continue
		}
		session.MarkMessage(last, "") // 可以直接提交最后一个，或者就只有一个个提交，for循环

	}
}

func (t testConsumerGroupHandler) ConsumeClaimbatchv2(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	log.Println("testConsumerGroupHandler.ConsumeClaimbatch")
	msgs := claim.Messages()
	var last *sarama.ConsumerMessage
	const batchSize = 100
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		var eg errgroup.Group
		var done bool
		for i := 0; i < batchSize; i++ {
			select {
			case <-ctx.Done():
				// 超时
				done = true
			case msg, ok := <-msgs:
				if !ok {
					//done = true
					cancel()
				}

				last = msg
				eg.Go(func() error {
					// 我在这里消费
					time.Sleep(time.Millisecond * 100)
					// 或者在这里重试
					log.Println(string(msg.Value))
					return nil
				})
			}
			if done {
				break
			}
		}
		/*
			ctx.Done() 通道立刻关闭，任何 <-ctx.Done() 的 goroutine 立即被唤醒。
			ctx.Err() 返回 context.Canceled（不是 DeadlineExceeded，因为是你主动取消，不是超时）。
			10 秒定时器被释放，不会等到 10 秒才触发，也没有资源泄漏。
			之后所有用这个 ctx 发起的请求、数据库操作、HTTP 调用，都会立即返回取消错误，不会继续执行。
		*/
		err := eg.Wait()
		if err != nil {
			// 这里怎么处理
			// 	在这里处理
			// 记录日志
			// 后者在这里重试
			continue
		}
		session.MarkMessage(last, "") // 可以直接提交最后一个，或者就只有一个个提交，for循环

	}
}

func (t testConsumerGroupHandler) ConsumeClaimbatchv3(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	log.Println("testConsumerGroupHandler.ConsumeClaimbatch")
	msgs := claim.Messages()
	var last *sarama.ConsumerMessage
	const batchSize = 100
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		var eg errgroup.Group
		var done bool
		for i := 0; i < batchSize && !done; i++ {
			select {
			case <-ctx.Done():
				// 超时
				done = true
			case msg, ok := <-msgs:
				if !ok {
					//done = true
					cancel()
				}

				last = msg
				eg.Go(func() error {
					// 我在这里消费
					time.Sleep(time.Millisecond * 100)
					// 或者在这里重试
					log.Println(string(msg.Value))
					return nil
				})
			}
		}
		/*
			ctx.Done() 通道立刻关闭，任何 <-ctx.Done() 的 goroutine 立即被唤醒。
			ctx.Err() 返回 context.Canceled（不是 DeadlineExceeded，因为是你主动取消，不是超时）。
			10 秒定时器被释放，不会等到 10 秒才触发，也没有资源泄漏。
			之后所有用这个 ctx 发起的请求、数据库操作、HTTP 调用，都会立即返回取消错误，不会继续执行。
		*/
		err := eg.Wait()
		if err != nil {
			// 这里怎么处理
			// 	在这里处理
			// 记录日志
			// 后者在这里重试
			continue
		}

		if last != nil {
			session.MarkMessage(last, "") // 可以直接提交最后一个，或者就只有一个个提交，for循环
		}
	}
}

type MyBizMsg struct {
	Name string `json:"name"`
}
