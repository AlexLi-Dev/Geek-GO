// Author: Lutong.li
package grpc

import "context"

type UserService interface {
	GetById(ctx context.Context, id int64) (User, error)
}

// 动态代理的实现
// GO 代码生成
type UserServiceHttpImpl struct{}

func (u *UserServiceHttpImpl) GetById(ctx context.Context, id int64) (User, error) {
	// 组装HTTP请求
	//TODO implement me
	panic("implement me")
}

//type User struct{}

// GO动态代理，代码生成技术
// GO 使用反射来注入一个GetByID的值
//type UserServiceV1 struct {
//	GetById(ctx context.Context, id int64) (User, error) `method:"get" path:"/user/:id"`
//}
