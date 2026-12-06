// Author: Lutong.li
package grpc

import (
	"net"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

func TestServer(t *testing.T) {
	// 这个是grpc的server
	server := grpc.NewServer()
	defer func() {
		// 优雅退出
		server.GracefulStop()
	}()

	// 我们业务的server
	userServer := &Server{}
	RegisterUserServiceServer(server, userServer)

	l, err := net.Listen("tcp", ":3344") // 创建一个监听端口为3344的监听器
	require.NoError(t, err)
	//err = server.Serve(l)
	//require.NoError(t, err)
	//fmt.Println("grpc server is running")

	go func() {
		if err := server.Serve(l); err != nil {
			panic(err)
		}
	}()
	select {}
	//server.GracefulStop() // 这是优雅退出
	//server.Stop()
	//GracefulStop() 和 Stop() 的核心区别在于对待正在处理中的 RPC 请求的态度：一个是“等它们做完再走”，另一个是“立刻切断，不管死活”。
}
