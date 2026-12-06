// Author: Lutong.li
package kafka

import (
	"fmt"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/stretchr/testify/require"
)

func TestAsyncProducerv2(t *testing.T) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true // 关键：不开这个，Successes() 永远收不到
	config.Producer.Return.Errors = true
	producer, err := sarama.NewAsyncProducer([]string{"localhost:9092"}, config)
	require.NoError(t, err)
	defer producer.Close()
	msgch := producer.Input()
	data := []byte(`{"name":"李路通"}`) // 注意有花括号，是完整对象
	msgch <- &sarama.ProducerMessage{
		Topic: "test_topic",
		Value: sarama.ByteEncoder(data),
	}
	fmt.Printf("sending: %s\n", string(data))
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
