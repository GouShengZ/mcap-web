package plugininfo

import (
	"errors"
	"io"
	"mcap-web/model"
	"os"

	"github.com/foxglove/mcap/go/mcap"
	"github.com/gin-gonic/gin"
)

type McapPlugin struct {
	file   *os.File
	reader *mcap.Reader
}

func NewMcapPlugin(filePath string) (Plugin, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}

	reader, err := mcap.NewReader(f)
	if err != nil {
		f.Close()
		return nil, err
	}

	return &McapPlugin{
		file:   f,
		reader: reader,
	}, nil
}

func (p *McapPlugin) Close() error {
	// mcap.Reader doesn't have a Close method that closes the underlying reader,
	// but we should close the file.
	return p.file.Close()
}

func (p *McapPlugin) Detail(c *gin.Context) (interface{}, error) {
	info, err := p.reader.Info()
	if err != nil {
		return nil, err
	}
	return info, nil
}

func (p *McapPlugin) Topic(c *gin.Context) (interface{}, error) {
	info, err := p.reader.Info()
	if err != nil {
		return nil, err
	}

	// Return channels as topics
	return info.Channels, nil
}

func (p *McapPlugin) Metadata(c *gin.Context) (interface{}, error) {
	info, err := p.reader.Info()
	if err != nil {
		return nil, err
	}

	var metadataList []*mcap.Metadata
	for _, idx := range info.MetadataIndexes {
		m, err := p.reader.GetMetadata(idx.Offset)
		if err != nil {
			return nil, err
		}
		metadataList = append(metadataList, m)
	}
	return metadataList, nil
}

func (p *McapPlugin) AttachmentIndex(c *gin.Context) (interface{}, error) {
	info, err := p.reader.Info()
	if err != nil {
		return nil, err
	}
	return info.AttachmentIndexes, nil
}

func (p *McapPlugin) AttachmentData(c *gin.Context) (interface{}, error) {
	var req struct {
		Offset *uint64 `form:"offset"`
		ID     *uint64 `uri:"id"`
	}
	c.ShouldBindQuery(&req)
	c.ShouldBindUri(&req)

	var offset uint64
	if req.ID != nil {
		offset = *req.ID
	} else if req.Offset != nil {
		offset = *req.Offset
	} else {
		return nil, errors.New("offset or id is required")
	}

	ar, err := p.reader.GetAttachmentReader(offset)
	if err != nil {
		return nil, err
	}

	data, err := io.ReadAll(ar.Data())
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"name":       ar.Name,
		"media_type": ar.MediaType,
		"data":       data,
	}, nil
}

func (p *McapPlugin) MsgData(c *gin.Context) (interface{}, error) {
	var req model.MsgDataReq
	// Use ShouldBind to support both Query and JSON Body
	if err := c.ShouldBind(&req); err != nil {
		return nil, err
	}

	opts := []mcap.ReadOpt{}
	if req.StartTime > 0 {
		opts = append(opts, mcap.After(req.StartTime))
	}
	if req.EndTime > 0 {
		opts = append(opts, mcap.Before(req.EndTime))
	}
	if len(req.Topics) > 0 {
		opts = append(opts, mcap.WithTopics(req.Topics))
	}

	it, err := p.reader.Messages(opts...)
	if err != nil {
		return nil, err
	}

	var messages []interface{}
	for {
		schema, channel, msg, err := it.Next(nil)
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		// Construct a response object for the message
		messages = append(messages, map[string]interface{}{
			"schema":  schema,
			"channel": channel,
			"message": msg,
		})
	}

	return messages, nil
}

func (p *McapPlugin) MsgDataSeek(c *gin.Context) (interface{}, error) {
	// Similar to MsgData but maybe with different logic.
	// For now, reuse MsgData logic or implement specific seek logic if needed.
	return p.MsgData(c)
}
