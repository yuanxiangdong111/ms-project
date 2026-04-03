package user

import (
	"log"

	"github.com/gin-gonic/gin"
	"test.com/project-user/project-api/router"
)

type RouterUser struct {
}

func init() {
	log.Println("init user router")
	ru := &RouterUser{}
	router.Register(ru)
}

func (ru *RouterUser) Router(r *gin.Engine) {
	// 初始化 RPC 客户端
	InitRpcUserClient()
	h := New()
	r.POST("/project/login/getCaptcha", h.getCaptcha)
}
