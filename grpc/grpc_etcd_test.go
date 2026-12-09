// Author: Lutong.li
package grpc

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	etcdv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/naming/endpoints"
	"go.etcd.io/etcd/client/v3/naming/resolver" // 使用的etcd里面resolve
	"google.golang.org/grpc"
	_ "google.golang.org/grpc/balancer/weightedroundrobin"
	"google.golang.org/grpc/credentials/insecure"
)

type EtcdTestSuite struct {
	suite.Suite
	client *etcdv3.Client
}

func (s *EtcdTestSuite) SetupTest() {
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

func (s *EtcdTestSuite) TestServer() {
	l, err := net.Listen("tcp", ":3344")
	require.NoError(s.T(), err)

	// en的point 以服务为维度，一个服务一个manager
	em, err := endpoints.NewManager(s.client, "service/user")
	require.NoError(s.T(), err)
	//em.AddEndpoint()     // 加入一个后端点
	//em.Update()          // 更新
	//em.List()            // 列出所有endpoint
	//em.DeleteEndpoint()  // 删除所有endpoint
	//em.NewWatchChannel() // 创建一个检测频道

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	/*
	 type Endpoint struct {
	 	// Addr is the server address on which a connection will be established.
	 	// Since etcd 3.1
	 	Addr string

	 	// Metadata is the information associated with Addr, which may be used
	 	// to make load balancing decision.
	 	// Since etcd 3.1
	 	//
	 	// Deprecated: The field is deprecated and will be removed in 3.7.
	 	Metadata any
	 }
	*/
	//addr := "127.0.0.1:3344"
	addr := GetOutboundIP() + ":3344"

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
		for now := range ticker.C {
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
			s.T().Log(now.String())
			cancel1()
		}
	}()

	server := grpc.NewServer()
	RegisterUserServiceServer(server, &Server{})
	err = server.Serve(l)
	require.NoError(s.T(), err)
	s.T().Log(err)
	//退出
	// 取消租约
	kaCancel()
	ctx, cancel = context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	err = em.DeleteEndpoint(ctx, key)
	require.NoError(s.T(), err)
	server.GracefulStop()
}

func (s *EtcdTestSuite) TestClient() {
	etcdResolver, err := resolver.NewBuilder(s.client)
	require.NoError(s.T(), err)
	etcdClient, err := grpc.Dial("etcd:///service/user", grpc.WithResolvers(etcdResolver), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(s.T(), err)
	client := NewUserServiceClient(etcdClient)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	resp, err := client.GetById(ctx, &GetByIdReq{
		Id: 1,
	})
	require.NoError(s.T(), err)
	fmt.Println(resp)
}

func (s *EtcdTestSuite) StartServer(addr string) {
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
	RegisterUserServiceServer(server, &Server{
		Name: addr,
	})
	err = server.Serve(l)
	require.NoError(s.T(), err)
	s.T().Log(err)
	//退出
	// 取消租约
	kaCancel()
	ctx, cancel = context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	err = em.DeleteEndpoint(ctx, key)
	require.NoError(s.T(), err)
	server.GracefulStop()
}

func (s *EtcdTestSuite) TestServer1() {
	go func() {
		s.StartServer(":8090")
	}()
	s.StartServer(":8091")
}

func TestEtcd(t *testing.T) {
	suite.Run(t, new(EtcdTestSuite))
}

// 拦截器

func (s *EtcdTestSuite) TestRoundRobinClinet() {

	etcdResolver, err := resolver.NewBuilder(s.client)
	require.NoError(s.T(), err)
	etcdClient, err := grpc.Dial("etcd:///service/user", grpc.WithResolvers(etcdResolver), grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`))
	require.NoError(s.T(), err)
	client := NewUserServiceClient(etcdClient)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	for i := int64(1); i < 10; i++ {
		resp, err := client.GetById(ctx, &GetByIdReq{
			Id: i,
		})
		require.NoError(s.T(), err)
		fmt.Println(resp)
	}
}

func (s *EtcdTestSuite) TestWeitghRoundRobinClinet() {

	etcdResolver, err := resolver.NewBuilder(s.client)
	require.NoError(s.T(), err)
	etcdClient, err := grpc.Dial("etcd:///service/user", grpc.WithResolvers(etcdResolver), grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(`{
    "loadBalancingConfig": [{
        "weighted_round_robin": {}
    }]
}`))
	require.NoError(s.T(), err)
	client := NewUserServiceClient(etcdClient)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	for i := int64(1); i < 10; i++ {
		resp, err := client.GetById(ctx, &GetByIdReq{
			Id: i,
		})
		require.NoError(s.T(), err)
		fmt.Println(resp)
	}
}
