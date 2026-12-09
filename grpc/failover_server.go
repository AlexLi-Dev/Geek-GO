// Author: Lutong.li
package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var _ UserServiceServer = (*Server)(nil) // 判断师傅实现 UserServiceServer 接口

type FailoverServer struct {
	Name                           string
	UnimplementedUserServiceServer // 嵌入，自动获得 mustEmbed 方法
}

func (s *FailoverServer) GetById(ctx context.Context, req *GetByIdReq) (*GetByIdResp, error) {
	// 根据 req 做实际逻辑
	//if req.Id <= 0 {
	//	// 返回错误：client 会收到 gRPC 错误（状态码 + message）
	//	return nil, status.Error(codes.InvalidArgument, "id must be positive")
	//}

	// 构造响应，这就是“反馈内容”
	return &GetByIdResp{
		Id:   req.Id,
		Name: "来自一只失败服务端节点" + s.Name,
	}, status.Error(codes.Unavailable, "模拟节点不可用")
}
