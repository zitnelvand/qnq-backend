package config

import "github.com/spf13/viper"

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

func NewConfig() *viper.Viper {
	return viper.New()
}
