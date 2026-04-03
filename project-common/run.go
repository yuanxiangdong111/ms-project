package common

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func Run(r *gin.Engine, srvName, addr string, stop func()) {
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 优雅关闭服务器
	go func() {
		log.Printf("%s running in %s\n", srvName, srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalln("listen error: ", err)
		}
	}()

	quit := make(chan os.Signal)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if stop != nil {
		stop()
	}
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalln("server forced to shutdown: ", err)
	}

	select {
	case <-ctx.Done():
		log.Println("等待3秒钟，完成未完成的请求")
	}

	log.Println("服务已关闭")
}
