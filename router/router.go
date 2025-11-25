package router

import (
	"mcap-web/handler"
	"mcap-web/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 使用链路追踪中间件
	r.Use(middleware.TracingMiddleware())

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 用户相关路由
		mcapWebAPI := api.Group("/mcapweb")
		{
			mcapWebAPI.GET("/info", handler.GetMcapWebInfo)
			mcapWebAPI.GET("/topic", handler.GetMcapWebTopic)
			mcapWebAPI.GET("/metadata", handler.GetMcapWebMetadata)
			mcapWebAPI.GET("/attachmentindex", handler.GetMcapWebAttachmentIndex)
			mcapWebAPI.GET("/attachment/:id", handler.GetMcapWebAttachmentByID)
			mcapWebAPI.POST("/msgdata", handler.PostMcapWebMsgData)
			mcapWebAPI.POST("/msgdata/seek", handler.PostMcapWebMsgDataSeek)
		}

		// 健康检查
		api.GET("/health", handler.HealthCheck)
	}

	return r
}
