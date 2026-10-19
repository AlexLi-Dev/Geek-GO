// Author: Lutong.li
package service

import (
	"context"
	"crypto/rand"
	_ "embed"
	"fmt"
	"log"
	"math/big"

	"github.com/AlexLi-Dev/webook/internal/repository"
	"github.com/AlexLi-Dev/webook/internal/service/sms"
)

type CodeServiceInterface interface {
	Send(ctx context.Context, username string, biz string, phone string) error
	Verify(ctx context.Context, biz string, phone string, expectedCode string) (bool, error)
}
type CodeService struct {
	repo   repository.CodeRepository
	smsSvc sms.Servicev2

	//retrySmsSvc sms.Servicev2 //加一个重试的短信业务
}

func NewCodeService(repo repository.CodeRepository, smsSvc sms.Servicev2) CodeServiceInterface {
	return &CodeService{
		repo:   repo,
		smsSvc: smsSvc,
	}
}

// send 发送验证码，参数
func (svc *CodeService) Send(ctx context.Context, username string, biz string, phone string) error {
	// 区别业务场景 biz
	// code := "6666"
	//setToRedis(code,key,time.Minute*10)
	//两个步骤，生成一个验证码
	// 塞进redis
	//发送出去
	code, err := svc.generateCode(6)
	fmt.Println(code)
	if err != nil {
		log.Println(err)
		return err
	}

	err = svc.repo.Store(ctx, biz, phone, code)
	if err != nil {
		log.Println(err)
		//有问题
		return err
	}

	//fmt.Println("准备发送的信息:", username, code)
	err = svc.smsSvc.Send(ctx, sms.SendReq{
		TplPath: biz + ".html",
		Subject: "您的验证码",
		Data: map[string]interface{}{
			"Name":   username,
			"Code":   code,
			"Expire": "3",
		},
		To: []string{phone},
	})
	if err != nil {
		// 这个地方怎么办？
		// 这意味着 redis有这个验证码，但是不好意思，你没发成功，用户根本收不到
		// 我能不能删掉这个验证码
		// 这个err 可能是超时的err，你都不知道，发出去了没有

		////retrySmsSvc sms.Servicev2 //加一个重试的短信业务 通过重试来解决

	}

	return err

}

func (svc *CodeService) Verify(ctx context.Context, biz string, phone string, expectedCode string) (bool, error) {
	// phone_code:$biz:181xxxxxx
	return svc.repo.Verify(ctx, biz, phone, expectedCode)
}

func (svc *CodeService) generateCode(length int) (string, error) {
	const charset = "23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	result := make([]byte, length)

	for i := 0; i < length; i++ {
		// 生成 [0, len(charset)) 范围内的安全随机数
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		result[i] = charset[num.Int64()]
	}
	return string(result), nil
}
