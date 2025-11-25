package config

import (
	"log"
)

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	Port string
}

var AppConfig *Config

func Init() {
	AppConfig = &Config{
		Server: ServerConfig{
			Port: ":8080",
		},
	}
	log.Println("配置加载完成")
}
