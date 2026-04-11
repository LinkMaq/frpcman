package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	DefaultAnnotationKey = "frpcman.io/expose"
	ReloadModeCommand    = "command"
	ReloadModeSignal     = "signal"
)

type Config struct {
	Kubeconfig              string      `yaml:"kubeconfig"`
	AnnotationFilterEnabled *bool       `yaml:"annotationFilterEnabled"`
	AnnotationKey           string      `yaml:"annotationKey"`
	HealthCheck             HealthCheck `yaml:"healthCheck"`
	FRPS                    FRPSConfig  `yaml:"frps"`
	FRPC                    FRPCConfig  `yaml:"frpc"`
}

type HealthCheck struct {
	TimeoutSeconds int `yaml:"timeoutSeconds"`
}

type FRPSConfig struct {
	ServerAddr string          `yaml:"serverAddr"`
	ServerPort int             `yaml:"serverPort"`
	Auth       AuthConfig      `yaml:"auth"`
	Transport  TransportConfig `yaml:"transport"`
}

type AuthConfig struct {
	Token string `yaml:"token"`
}

type TransportConfig struct {
	TLS TLSConfig `yaml:"tls"`
}

type TLSConfig struct {
	Enable        *bool  `yaml:"enable"`
	ServerName    string `yaml:"serverName"`
	TrustedCAFile string `yaml:"trustedCaFile"`
	CertFile      string `yaml:"certFile"`
	KeyFile       string `yaml:"keyFile"`
}

type FRPCConfig struct {
	ConfigPath    string `yaml:"configPath"`
	ReloadMode    string `yaml:"reloadMode"`
	ReloadCommand string `yaml:"reloadCommand"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.applyDefaults(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c *Config) applyDefaults() error {
	if c.AnnotationFilterEnabled == nil {
		enabled := true
		c.AnnotationFilterEnabled = &enabled
	}
	if c.AnnotationKey == "" {
		c.AnnotationKey = DefaultAnnotationKey
	}
	if c.HealthCheck.TimeoutSeconds <= 0 {
		c.HealthCheck.TimeoutSeconds = 2
	}
	if c.FRPC.ReloadMode == "" {
		c.FRPC.ReloadMode = ReloadModeCommand
	}

	return c.Validate()
}

func (c Config) IsAnnotationFilterEnabled() bool {
	return c.AnnotationFilterEnabled == nil || *c.AnnotationFilterEnabled
}

func (c Config) Validate() error {
	if c.FRPS.ServerAddr == "" {
		return errors.New("frps.serverAddr is required")
	}
	if c.FRPS.ServerPort <= 0 {
		return errors.New("frps.serverPort must be greater than 0")
	}
	if c.FRPC.ConfigPath == "" {
		return errors.New("frpc.configPath is required")
	}
	switch c.FRPC.ReloadMode {
	case ReloadModeCommand, ReloadModeSignal:
	default:
		return fmt.Errorf("unsupported frpc.reloadMode %q", c.FRPC.ReloadMode)
	}
	if c.FRPC.ReloadCommand == "" {
		return errors.New("frpc.reloadCommand is required")
	}
	if dir := filepath.Dir(c.FRPC.ConfigPath); dir == "" || dir == "." {
		return fmt.Errorf("frpc.configPath must include a directory: %q", c.FRPC.ConfigPath)
	}
	return nil
}
