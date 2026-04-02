package user

import (
	"context"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"log"
	"net/http"
	common "test.com/project-user/project-common"
	"test.com/project-user/project-user/pkg/dao"
	"test.com/project-user/project-user/pkg/model"
	"test.com/project-user/project-user/pkg/repo"
	"time"
)

type HandlerUser struct {
	cache repo.Cache
}

func New() *HandlerUser {
	return &HandlerUser{
		cache: dao.Rc,
	}
}

func (h *HandlerUser) getCaptcha(ctx *gin.Context) {
	rsp := &common.Result{}

	// 1.获取参数
	mobile := ctx.PostForm("mobile")
	// 2.参数校验
	if !common.VerifyMobile(mobile) {
		ctx.JSON(http.StatusOK, rsp.Fail(model.IllegalMobile, "invalid mobile"))
		return
	}

	// 3.生成验证码
	code := "123456"

	go func() {
		time.Sleep(2 * time.Second)
		zap.L().Info("生成验证码成功", zap.String("mobile", mobile), zap.String("code", code))
		zap.L().Debug("将手机号和验证码存储到redis", zap.String("mobile", mobile), zap.String("code", code))
		zap.L().Warn("将手机号和验证码存储到redis", zap.String("mobile", mobile), zap.String("code", code))
		zap.L().Error("将手机号和验证码存储到redis失败", zap.String("mobile", mobile), zap.String("code", code))
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		err := h.cache.Put(c, "REGISTER_"+mobile, code, 5*time.Minute)

		if err != nil {
			log.Printf("将手机号和验证码存储到redis失败：REGISTER_%s:%s, err: %v\n", mobile, code, err)
			return
		}

		log.Printf("将手机号和验证码存储到redis成功：REGISTER_%s:%s\n", mobile, code)
	}()

	ctx.JSON(http.StatusOK, rsp.Success(code))
}
