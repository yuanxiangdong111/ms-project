package main

import (
	"github.com/gin-gonic/gin"
	"log"
	srv "test.com/project-user/project-common"
	"test.com/project-user/project-common/logs"
	_ "test.com/project-user/project-user/api"
	"test.com/project-user/project-user/router"
)

func main() {
	r := gin.Default()

	lc := &logs.LogConfig{
		DebugFileName: "/Users/hutoushayu/github_code/ms_project/project-common/logs/debug/debug.log",
		InfoFileName:  "/Users/hutoushayu/github_code/ms_project/project-common/logs/info/info.log",
		WarnFileName:  "/Users/hutoushayu/github_code/ms_project/project-common/logs/warn/warn.log",
		MaxSize:       500,
		MaxBackups:    3,
		MaxAge:        28,
	}

	if err := logs.InitLogger(lc); err != nil {
		log.Fatalln(err)
	}

	router.InitRouter(r)

	srv.Run(r, "project-user", ":8080")
}
