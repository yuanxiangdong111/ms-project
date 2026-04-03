package main

import (
	"github.com/gin-gonic/gin"
	_ "test.com/project-user/project-api/api/user"
	"test.com/project-user/project-api/config"
	"test.com/project-user/project-api/router"
	srv "test.com/project-user/project-common"
)

func main() {
	r := gin.Default()
	// 注册路由
	router.InitRouter(r)

	srv.Run(r, config.C.SC.Name, config.C.SC.Addr, nil)
}
