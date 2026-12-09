// Author: Lutong.li
package grpc

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	etcdv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/naming/endpoints"
	"go.etcd.io/etcd/client/v3/naming/resolver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type FailoverTestSuite struct {
	suite.Suite
	client *etcdv3.Client
}

func (s *FailoverTestSuite) SetupTest() {
	//ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	//defer cancel
	// 127.0.0.1:12379
	client, err := etcdv3.New(etcdv3.Config{
		Endpoints:   []string{"127.0.0.1:12379"},
		DialTimeout: 5 * time.Second,
	})
	require.NoError(s.T(), err)
	s.client = client
}

func TestFailoverServer_RR(t *testing.T) {
	suite.Run(t, new(FailoverTestSuite))
}

func (s *FailoverTestSuite) TestServer() {
	go func() {
		failUsersvc := &FailoverServer{
			Name: "failed server 端口为: 9090",
		}
		s.StartServer(":9090", failUsersvc)
	}()

	successUsersvc := &Server{
		Name: "success server 端口为：9091",
	}
	s.StartServer(":9091", successUsersvc)
}

func (s *FailoverTestSuite) StartServer(addr string, serverinterface any) {
	l, err := net.Listen("tcp", addr)
	require.NoError(s.T(), err)

	// en的point 以服务为维度，一个服务一个manager
	em, err := endpoints.NewManager(s.client, "service/user")
	require.NoError(s.T(), err)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	//addr := "127.0.0.1:3344"
	//addr = GetOutboundIP() + addr
	addr = "127.0.0.1" + addr

	// 这一步之前完成所哟u的启动的准备工作，包括缓存预加载之类的事情
	key := "service/user" + "/" + addr

	// etcd租约
	// ctx是控制发送 创建租约请求的 时间
	ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var ttl int64 = 30                         // 单位是秒
	leaseResp, err := s.client.Grant(ctx, ttl) // 租期的长度

	err = em.AddEndpoint(ctx, key, endpoints.Endpoint{
		Addr: addr,
		//Metadata: time.Now().String(), // 可以传入分组信息，权重信息，机房信息以及 动态判定负载的时候要，负载信息写入这里
		Metadata: map[string]any{
			"weight": 200,
		},
	}, etcdv3.WithLease(leaseResp.ID))
	require.NoError(s.T(), err)
	// 操作续约
	kaCtx, kaCancel := context.WithCancel(context.Background())
	go func() {
		channel, err := s.client.KeepAlive(kaCtx, leaseResp.ID)
		require.NoError(s.T(), err)
		for kaResp := range channel {
			s.T().Log(kaResp.String())
		}
	}()

	go func() {
		ticker := time.NewTicker(time.Second)
		//for now := range ticker.C {
		for range ticker.C {
			ctx1, cancel1 := context.WithTimeout(context.Background(), time.Second*3)
			// Addpoint是一个覆盖的语意，如果有key了，那就是upsert
			err = em.AddEndpoint(ctx1, key, endpoints.Endpoint{
				Addr: addr,
				//Metadata: time.Now().String(), // 可以传入分组信息，权重信息，机房信息以及 动态判定负载的时候要，负载信息写入这里
				Metadata: map[string]any{
					"weight": 200,
				},
			}, etcdv3.WithLease(leaseResp.ID))
			require.NoError(s.T(), err)
			//s.T().Log(now.String())
			cancel1()
		}
	}()

	server := grpc.NewServer()
	switch serverinterface.(type) {
	case *Server:
		RegisterUserServiceServer(server, serverinterface.(*Server))
	case *FailoverServer:
		RegisterUserServiceServer(server, serverinterface.(*FailoverServer))
	}
	//RegisterUserServiceServer(server, &Server{
	//	Name: addr,
	//})

	defer func() {
		kaCancel()
		ctx, cancel = context.WithTimeout(context.Background(), time.Second*3)
		defer cancel()
		err = em.DeleteEndpoint(ctx, key)
		require.NoError(s.T(), err)
		server.GracefulStop()
	}()

	err = server.Serve(l)
	require.NoError(s.T(), err)
	s.T().Log(err)
	//退出
	// 取消租约

}

func (s *FailoverTestSuite) TestRRClient() {
	etcdResolver, err := resolver.NewBuilder(s.client)
	require.NoError(s.T(), err)
	etcdClient, err := grpc.Dial("etcd:///service/user", grpc.WithResolvers(etcdResolver), grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(`{
    "loadBalancingConfig": [{"round_robin":{}}],
    "methodConfig": [{
        "name": [{"service": "UserService"}],
        "retryPolicy": {
            "maxAttempts": 5, 
            "initialBackoff": "0.1s",
            "maxBackoff": "1s",
            "backoffMultiplier": 2,
            "retryableStatusCodes": ["UNAVAILABLE"]
        }
    }]
}`))
	/*
		maxAttempts:最大重试次数。
		initBackoff:重试间隔的初始值。
		maxBackoff:重试间隔的最大值。
		backoffMultiplier:重试间隔的增长系数。
	*/
	require.NoError(s.T(), err)
	client := NewUserServiceClient(etcdClient)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	for i := int64(1); i < 10; i++ {
		resp, err := client.GetById(ctx, &GetByIdReq{
			Id: i,
		})
		//require.NoError(s.T(), err)
		assert.NoError(s.T(), err)
		fmt.Println("\r\n", resp)
	}
}
