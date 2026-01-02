package config

import (
	"fmt"
	"net/url"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		ListenAddress string `mapstructure:"listen_address"`
		Port          int    `mapstructure:"port"`
	} `mapstructure:"server"`

	Proxy struct {
		TargetURL string `mapstructure:"target_url"`
		TLSVerify bool   `mapstructure:"tls_verify"`
	} `mapstructure:"proxy"`

	Admin struct {
		Username string `mapstructure:"username"`
		Password string `mapstructure:"password"`
	} `mapstructure:"admin"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("fatal error config file: %s", err)
	}

	var c Config
	if err := viper.Unmarshal(&c); err != nil {
		return nil, err
	}

	// Validate Target URL
	if _, err := url.ParseRequestURI(c.Proxy.TargetURL); err != nil {
		return nil, fmt.Errorf("invalid target_url: %s", err)
	}

	return &c, nil
}
