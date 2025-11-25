package main

import (
	"mcap-web/config"
	"mcap-web/router"
)

func main() {
	// 加载配置
	config.Init()

	// 初始化路由
	r := router.SetupRouter()

	// 启动服务器
	r.Run(config.AppConfig.Server.Port)
}
