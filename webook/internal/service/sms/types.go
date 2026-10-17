// Author: Lutong.li
package sms

import "context"

// Service 发送短信的抽象
type Service interface {
	Send(ctx context.Context, tplId string, args []string, numbers ...string) error
}

type SendReq struct {
	TplPath string
	Subject string
	Data    map[string]interface{}
	To      []string
}

type Servicev2 interface {
	Send(ctx context.Context, req SendReq) error
}
