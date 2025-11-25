package service

import (
	"errors"
	plugininfo "mcap-web/service/plugin_info"
	"path/filepath"
	"strings"
)

func GetPlugin(filePath string) (plugininfo.Plugin, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".mcap":
		return plugininfo.NewMcapPlugin(filePath)
	default:
		return nil, errors.New("unsupported file type: " + ext)
	}
}
