// Author: Lutong.li
package grpc

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestClient(t *testing.T) {
	conn, err := grpc.Dial("localhost:8090", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	// 创建客户端的句柄
	client := NewUserServiceClient(conn)

	// 准备发起grpc调用
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3) // 控制超时
	defer cancel()
	resp, err := client.GetById(ctx, &GetByIdReq{
		Id: 123,
	})
	if err != nil {
		panic(err)
	}
	t.Log(resp)
}
