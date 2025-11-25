package plugininfo

import "github.com/gin-gonic/gin"

// Plugin 定义了 MCAP Web 插件需要实现的接口
type Plugin interface {
	// Detail 获取 MCAP 文件的详细信息
	Detail(c *gin.Context) (interface{}, error)

	// Topic 获取 MCAP 文件中的主题列表
	Topic(c *gin.Context) (interface{}, error)

	// Metadata 获取 MCAP 文件的元数据
	Metadata(c *gin.Context) (interface{}, error)

	// AttachmentIndex 获取附件索引列表
	AttachmentIndex(c *gin.Context) (interface{}, error)

	// AttachmentData 根据 ID 获取附件数据
	AttachmentData(c *gin.Context) (interface{}, error)

	// MsgData 获取消息数据
	MsgData(c *gin.Context) (interface{}, error)

	// MsgDataSeek 定位并获取消息数据
	MsgDataSeek(c *gin.Context) (interface{}, error)

	// Close 关闭插件，释放资源
	Close() error
}
