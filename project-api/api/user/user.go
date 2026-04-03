package user

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	common "test.com/project-user/project-common"
	"test.com/project-user/project-common/errs"
	loginServiceV1 "test.com/project-user/project-user/pkg/service/login.service.v1"
)

type HandlerUser struct{}

func New() *HandlerUser {
	return &HandlerUser{}
}

func (h *HandlerUser) getCaptcha(ctx *gin.Context) {
	result := &common.Result{}
	mobile := ctx.PostForm("mobile")
	c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	rsp, err := LoginServiceClient.GetCaptcha(c, &loginServiceV1.CaptchaRequest{
		Mobile: mobile,
	})
	if err != nil {
		code, msg := errs.ParseGrpcError(err)
		ctx.JSON(http.StatusOK, result.Fail(code, msg))
		return
	}
	ctx.JSON(http.StatusOK, result.Success(rsp.GetCode()))

}
