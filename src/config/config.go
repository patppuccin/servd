package config

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gopkg.in/yaml.v3"
)

//go:embed servd-config.yaml
var ServdConfigTemplate string

//go:embed service-config.yaml
var ServiceConfigTemplate string

type Console struct {
	Editor       string `yaml:"editor"`
	LogLevel     string `yaml:"log_level"`
	NoColor      bool   `yaml:"no_color"`
	OutputFormat string `yaml:"output_format"`
}

type Manager struct {
	PidFile             string `yaml:"pid_file"`
	HealthCheckInterval int    `yaml:"health_check_interval"`
	MetricsEnabled      bool   `yaml:"metrics_enabled"`
	MetricsPort         int    `yaml:"metrics_port"`
	MetricsAddress      string `yaml:"metrics_address"`
	MetricsPath         string `yaml:"metrics_path"`
	UIEnabled           bool   `yaml:"ui_enabled"`
	UIPort              int    `yaml:"ui_port"`
	UIAddress           string `yaml:"ui_address"`
	APIEnabled          bool   `yaml:"api_enabled"`
	APIPort             int    `yaml:"api_port"`
	APIAddress          string `yaml:"api_address"`
}

type Services struct {
	RootDir             string `yaml:"root_dir"` // ✅ matches YAML
	StartTimeoutSeconds int    `yaml:"start_timeout_seconds"`
	StopTimeoutSeconds  int    `yaml:"stop_timeout_seconds"`
	RestartPolicy       string `yaml:"restart_policy"`
	RestartDelaySeconds int    `yaml:"restart_delay_seconds"`
	MaxRestarts         int    `yaml:"max_restarts"`
}

type Logs struct {
	RootDir    string `yaml:"root_dir"` // ✅ matches YAML
	Format     string `yaml:"format"`
	MaxSizeMB  int    `yaml:"max_size_mb"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAgeDays int    `yaml:"max_age_days"`
	Compress   bool   `yaml:"compress"`
}

type Notifications struct {
	Enabled bool `yaml:"enabled"`
}

type ServdConfig struct {
	Console       Console       `yaml:"console"`
	Manager       Manager       `yaml:"manager"`
	Services      Services      `yaml:"services"`
	Logs          Logs          `yaml:"logs"`
	Notifications Notifications `yaml:"notifications"`
}

func (c *ServdConfig) ExpandPaths() (*ServdConfig, error) {
	return c, nil
}

func GetConfigFilePath() string {
	if envPath := os.Getenv("SERVD_CONFIG"); envPath != "" {
		return envPath
	}
	if runtime.GOOS == "windows" {
		programData := os.Getenv("ProgramData")
		if programData == "" {
			programData = "C:\\ProgramData"
		}
		return filepath.Join(programData, "servd", "config.yaml")
	}
	return "/etc/servd/config.yaml"
}

func GetConfig(configPath string) (*ServdConfig, error) {
	if configPath == "" {
		return nil, fmt.Errorf("config path is empty")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found at '%s'", configPath)
	} else if err != nil {
		return nil, fmt.Errorf("failed to access config file: %w", err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	cfg := &ServdConfig{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Expand template paths
	return cfg.ExpandPaths()
}
