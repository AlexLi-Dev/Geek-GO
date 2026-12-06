// Author: Lutong.li
package article

import (
	"context"
	"time"

	"gitee.com/geekbang/basic-go/webook/interactive/repository"
	"github.com/AlexLi-Dev/webook/pkg/logger"
	"github.com/AlexLi-Dev/webook/pkg/saramax"
	"github.com/IBM/sarama"
)

type Consumer interface {
	Start() error
}

type KafkaConsumer struct {
	client sarama.Client
	repo   repository.InteractiveRepository
	l      logger.Logger
}

func (k *KafkaConsumer) Start() error {
	cg, err := sarama.NewConsumerGroupFromClient("Interactive", k.client)
	if err != nil {
		return err
	}
	defer cg.Close()
	go func() {
		err := cg.Consume(context.Background(), []string{"artice_read"}, saramax.NewHander[ReadEvent](k.l, k.Consumer))
		if err != nil {
			k.l.Error("退出了消费循环异常", logger.Error(err))
		}
	}()
	return err
}

func (k *KafkaConsumer) Consumer(msg *sarama.ConsumerMessage, t ReadEvent) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return k.repo.IncreadCnt(ctx, "artice_read", t.Aid)
}
