package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Sync SyncConfig `mapstructure:"sync"`
}

type SyncConfig struct {
	Provider   string       `mapstructure:"provider"`
	RemotePath string       `mapstructure:"remote_path"`
	WebDAV     WebDAVConfig `mapstructure:"webdav"`
}

type WebDAVConfig struct {
	URL      string `mapstructure:"url"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("toml")

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c Config) Validate() error {
	if c.Sync.Provider == "" {
		return fmt.Errorf("sync.provider is required")
	}
	if c.Sync.Provider != "webdav" {
		return fmt.Errorf("unsupported sync.provider %q", c.Sync.Provider)
	}
	if c.Sync.RemotePath == "" {
		return fmt.Errorf("sync.remote_path is required")
	}
	if c.Sync.WebDAV.URL == "" {
		return fmt.Errorf("sync.webdav.url is required")
	}
	if c.Sync.WebDAV.Username == "" {
		return fmt.Errorf("sync.webdav.username is required")
	}
	if c.Sync.WebDAV.Password == "" {
		return fmt.Errorf("sync.webdav.password is required")
	}
	return nil
}
