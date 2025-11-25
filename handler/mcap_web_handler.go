package handler

import (
	"mcap-web/model"
	"mcap-web/service"
	plugininfo "mcap-web/service/plugin_info"
	"mcap-web/util"

	"github.com/gin-gonic/gin"
)

// getPlugin 辅助函数：获取插件实例
func getPlugin(c *gin.Context, filePath string) (plugininfo.Plugin, error) {
	if filePath == "" {
		util.BadRequestResponse(c, "file path is required")
		return nil, nil
	}
	plugin, err := service.GetPlugin(filePath)
	if err != nil {
		util.InternalErrorResponse(c, err.Error())
		return nil, err
	}

	if plugin == nil {
		util.NotFoundResponse(c, "plugin not found")
		return nil, nil
	}

	return plugin, nil
}

// GetMcapWebInfo 获取 MCAP 文件详细信息
func GetMcapWebInfo(c *gin.Context) {
	req := model.InfoReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		util.BadRequestResponse(c, "invalid request parameters: "+err.Error())
		return
	}
	plugin, err := getPlugin(c, req.FilePath)
	if err != nil || plugin == nil {
		return
	}
	defer plugin.Close()

	result, err := plugin.Detail(c)
	if err != nil {
		util.InternalErrorResponse(c, err.Error())
		return
	}

	util.SuccessResponse(c, result)
}

// GetMcapWebTopic 获取主题列表
func GetMcapWebTopic(c *gin.Context) {
	req := model.InfoReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		util.BadRequestResponse(c, "invalid request parameters: "+err.Error())
		return
	}
	plugin, err := getPlugin(c, req.FilePath)
	if err != nil || plugin == nil {
		return
	}
	defer plugin.Close()

	result, err := plugin.Topic(c)
	if err != nil {
		util.InternalErrorResponse(c, err.Error())
		return
	}

	util.SuccessResponse(c, result)
}

// GetMcapWebMetadata 获取元数据
func GetMcapWebMetadata(c *gin.Context) {
	req := model.InfoReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		util.BadRequestResponse(c, "invalid request parameters: "+err.Error())
		return
	}
	plugin, err := getPlugin(c, req.FilePath)
	if err != nil || plugin == nil {
		return
	}
	defer plugin.Close()

	result, err := plugin.Metadata(c)
	if err != nil {
		util.InternalErrorResponse(c, err.Error())
		return
	}

	util.SuccessResponse(c, result)
}

// GetMcapWebAttachmentIndex 获取附件索引
func GetMcapWebAttachmentIndex(c *gin.Context) {
	req := model.InfoReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		util.BadRequestResponse(c, "invalid request parameters: "+err.Error())
		return
	}
	plugin, err := getPlugin(c, req.FilePath)
	if err != nil || plugin == nil {
		return
	}
	defer plugin.Close()

	result, err := plugin.AttachmentIndex(c)
	if err != nil {
		util.InternalErrorResponse(c, err.Error())
		return
	}

	util.SuccessResponse(c, result)
}

// GetMcapWebAttachmentByID 根据 ID 获取附件数据
func GetMcapWebAttachmentByID(c *gin.Context) {
	req := model.InfoReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		util.BadRequestResponse(c, "invalid request parameters: "+err.Error())
		return
	}
	plugin, err := getPlugin(c, req.FilePath)
	if err != nil || plugin == nil {
		return
	}
	defer plugin.Close()

	result, err := plugin.AttachmentData(c)
	if err != nil {
		util.InternalErrorResponse(c, err.Error())
		return
	}

	util.SuccessResponse(c, result)
}

// PostMcapWebMsgData 获取消息数据
func PostMcapWebMsgData(c *gin.Context) {
	req := model.InfoReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		util.BadRequestResponse(c, "invalid request parameters: "+err.Error())
		return
	}
	plugin, err := getPlugin(c, req.FilePath)
	if err != nil || plugin == nil {
		return
	}
	defer plugin.Close()

	result, err := plugin.MsgData(c)
	if err != nil {
		util.InternalErrorResponse(c, err.Error())
		return
	}

	util.SuccessResponse(c, result)
}

// PostMcapWebMsgDataSeek 定位并获取消息数据
func PostMcapWebMsgDataSeek(c *gin.Context) {
	req := model.InfoReq{}
	if err := c.ShouldBindQuery(&req); err != nil {
		util.BadRequestResponse(c, "invalid request parameters: "+err.Error())
		return
	}
	plugin, err := getPlugin(c, req.FilePath)
	if err != nil || plugin == nil {
		return
	}
	defer plugin.Close()

	result, err := plugin.MsgDataSeek(c)
	if err != nil {
		util.InternalErrorResponse(c, err.Error())
		return
	}

	util.SuccessResponse(c, result)
}
