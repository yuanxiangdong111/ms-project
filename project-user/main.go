package main

import (
	"github.com/gin-gonic/gin"
	srv "test.com/project-user/project-common"
	"test.com/project-user/project-user/config"
	"test.com/project-user/project-user/router"
)

func main() {
	r := gin.Default()
	// 注册路由
	router.InitRouter(r)
	// 注册 GRPC
	gc := router.RegisterGrpc()
	// grpc 注册到 etcd
	router.RegisterEtcdServer()
	stop := func() {
		gc.Stop()
	}
	srv.Run(r, config.C.SC.Name, config.C.SC.Addr, stop)
}
