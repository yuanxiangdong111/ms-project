package config

import (
	"log"
	"os"

	"github.com/spf13/viper"
	"test.com/project-user/project-common/logs"
)

var C = InitConfig()

type Config struct {
	Viper      *viper.Viper
	SC         *ServerConfig
	GC         *GrpcConfig
	EtcdConfig *EtcdConfig
}

// ServerConfig 是服务器相关的配置结构体，可以根据需要添加字段
type ServerConfig struct {
	Name string
	Addr string
}

type GrpcConfig struct {
	Addr    string
	Name    string
	Version string
	Weight  int64
}

type EtcdConfig struct {
	Addr []string
}

func InitConfig() *Config {
	// 这里可以添加更多的配置初始化逻辑，例如读取环境变量、加载配置文件等
	cfg := &Config{
		Viper: viper.New(),
	}
	workDir, _ := os.Getwd()
	cfg.Viper.SetConfigName("config")                        // 配置文件名
	cfg.Viper.SetConfigType("yaml")                          // 配置文件类型
	cfg.Viper.AddConfigPath(workDir + "/project-api/config") // 配置文件路径
	err := cfg.Viper.ReadInConfig()                          // 读取配置文件
	if err != nil {
		log.Fatalln(err.Error())
	}
	cfg.ReadServerConfig()
	cfg.InitZapLogger()
	cfg.ReadEtcdConfig()
	return cfg
}

func (c *Config) InitZapLogger() {
	lc := &logs.LogConfig{
		DebugFileName: c.Viper.GetString("zap.debugFileName"),
		InfoFileName:  c.Viper.GetString("zap.infoFileName"),
		WarnFileName:  c.Viper.GetString("zap.warnFileName"),
		MaxSize:       c.Viper.GetInt("zap.maxSize"),
		MaxBackups:    c.Viper.GetInt("zap.maxBackups"),
		MaxAge:        c.Viper.GetInt("zap.maxAge"),
	}
	if err := logs.InitLogger(lc); err != nil {
		log.Fatalln(err)
	}

}

func (c *Config) ReadServerConfig() {
	sc := &ServerConfig{}
	sc.Name = c.Viper.GetString("server.name")
	sc.Addr = c.Viper.GetString("server.addr")
	c.SC = sc
}
func (c *Config) ReadEtcdConfig() {
	ec := &EtcdConfig{}
	var addr []string
	if err := c.Viper.UnmarshalKey("etcd.addr", &addr); err != nil {
		log.Fatalln(err)
	}
	ec.Addr = addr
	c.EtcdConfig = ec
}
