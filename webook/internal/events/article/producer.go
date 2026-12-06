// Author: Lutong.li
package article

import (
	"context"
	"encoding/json"

	"github.com/IBM/sarama"
)

type ReadEvent struct {
	Uid int64
	Aid int64
}

type Producer interface {
	ProduceReadEvent(ctx context.Context, evt ReadEvent) error
}

type KafkaSyncProducer struct {
	producer sarama.SyncProducer
}

func (k *KafkaSyncProducer) ProduceReadEvent(ctx context.Context, evt ReadEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	_, _, err = k.producer.SendMessage(&sarama.ProducerMessage{
		Topic: "read_article",
		Value: sarama.ByteEncoder(data),
	})
	return err
}

func NewKafkaSyncProducer(pc sarama.SyncProducer) *KafkaSyncProducer {
	return &KafkaSyncProducer{
		producer: pc,
	}
}
