package login_service_v1

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.uber.org/zap"
	common "test.com/project-user/project-common"
	"test.com/project-user/project-common/errs"
	"test.com/project-user/project-user/pkg/dao"
	"test.com/project-user/project-user/pkg/model"
)

type LoginService struct {
	UnimplementedLoginServiceServer
	cache *dao.RedisCache
}

func New() *LoginService {
	return &LoginService{
		cache: dao.Rc,
	}
}

func (ls *LoginService) GetCaptcha(ctx context.Context, req *CaptchaRequest) (*CaptchaResponse, error) {
	// 1.获取参数
	mobile := req.GetMobile()
	// 2.参数校验
	if !common.VerifyMobile(mobile) {
		return nil, errs.GrpcErr(model.IllegalMobile)
	}

	// 3.生成验证码
	code := "123456"
	fmt.Println("aaaa")
	go func() {
		time.Sleep(2 * time.Second)
		zap.L().Info("生成验证码成功", zap.String("mobile", mobile), zap.String("code", code))
		zap.L().Debug("将手机号和验证码存储到redis", zap.String("mobile", mobile), zap.String("code", code))
		zap.L().Warn("将手机号和验证码存储到redis", zap.String("mobile", mobile), zap.String("code", code))
		zap.L().Error("将手机号和验证码存储到redis失败", zap.String("mobile", mobile), zap.String("code", code))
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		err := ls.cache.Put(c, "REGISTER_"+mobile, code, 5*time.Minute)

		if err != nil {
			log.Printf("将手机号和验证码存储到redis失败：REGISTER_%s:%s, err: %v\n", mobile, code, err)
			return
		}

		log.Printf("将手机号和验证码存储到redis成功：REGISTER_%s:%s\n", mobile, code)
	}()

	return &CaptchaResponse{
		Code: code,
	}, nil
}
