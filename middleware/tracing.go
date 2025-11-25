package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TracingMiddleware 链路追踪中间件
func TracingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 生成或获取 TraceID
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = uuid.New().String()
		}

		// 将 TraceID 存储到上下文中
		c.Set("trace_id", traceID)

		// 设置响应头
		c.Header("X-Trace-ID", traceID)

		// 记录请求开始时间
		startTime := time.Now()

		// 记录请求信息
		fmt.Printf("[TRACE] %s | TraceID: %s | Method: %s | Path: %s | ClientIP: %s\n",
			startTime.Format("2006-01-02 15:04:05"),
			traceID,
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
		)

		// 继续处理请求
		c.Next()

		// 记录请求结束信息
		duration := time.Since(startTime)
		statusCode := c.Writer.Status()

		fmt.Printf("[TRACE] %s | TraceID: %s | Status: %d | Duration: %v\n",
			time.Now().Format("2006-01-02 15:04:05"),
			traceID,
			statusCode,
			duration,
		)
	}
}
