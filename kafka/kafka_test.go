// Author: Lutong.li
package kafka

import (
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/stretchr/testify/require"
)

func TestKafkaSend(t *testing.T) {
	addr := []string{"localhost:9092"}
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll // 等所有 ISR 确认，最可靠
	config.Producer.Return.Successes = true          // 同步生产者必须为 true
	config.Producer.Return.Errors = true             // 同步生产者必须为 true
	config.Producer.Partitioner = sarama.NewHashPartitioner
	producer, err := sarama.NewSyncProducer(addr, config)
	if err != nil {
		log.Fatal(err)
	}
	defer producer.Close()

	msg := &sarama.ProducerMessage{
		Topic: "test_topic",
		Value: sarama.StringEncoder("hello"),
		Headers: []sarama.RecordHeader{
			{
				Key:   []byte("trace_id"),
				Value: []byte("123"),
			},
		},
		Metadata: "元数据",
	}
	partition, offset, err := producer.SendMessage(msg)
	fmt.Println(partition, offset, err)

}

func TestKafkaCostumener(t *testing.T) {
	config := sarama.NewConfig()
	config.Version = sarama.V2_6_0_0 // 按你的 Broker 版本调整

	consumer, err := sarama.NewConsumer([]string{"localhost:9092"}, config)
	if err != nil {
		log.Fatal("create consumer:", err)
	}
	defer consumer.Close()

	// 指定 topic 和分区（分区 0）
	partitionConsumer, err := consumer.ConsumePartition("test_topic", 0, sarama.OffsetNewest)
	if err != nil {
		log.Fatal("consume partition:", err)
	}
	defer partitionConsumer.Close()

	timeout := time.After(10 * time.Second)
	time.Sleep(5 * time.Second)
	for {
		select {
		case msg := <-partitionConsumer.Messages():
			fmt.Printf("partition=%d offset=%d value=%s\n",
				msg.Partition, msg.Offset, string(msg.Value))
			for _, v := range msg.Headers {
				fmt.Printf("header[%s]=%s\n", string(v.Key), string(v.Value))
			}
			return
		case <-timeout:
			t.Fatal("timeout waiting for message")
		}
	}
}

func TestAsyncProducer(t *testing.T) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true // 关键：不开这个，Successes() 永远收不到
	config.Producer.Return.Errors = true
	producer, err := sarama.NewAsyncProducer([]string{"localhost:9092"}, config)
	require.NoError(t, err)
	defer producer.Close()
	msgch := producer.Input()
	msgch <- &sarama.ProducerMessage{
		Topic: "test_topic",
		Value: sarama.StringEncoder("hello"),
	}
	errCh := producer.Errors()
	sussCh := producer.Successes()
	timeout := time.After(5 * time.Second)
	select {
	case err := <-errCh:
		val, _ := err.Msg.Value.Encode()
		t.Log("error:", err.Err, string(val))
		return // 收到一条就结束
	case msg := <-sussCh:
		val, _ := msg.Value.Encode()
		t.Log("success:", string(val))
		return // 收到一条就结束
	case <-timeout:
		t.Fatal("timeout waiting for result")
	}
}
