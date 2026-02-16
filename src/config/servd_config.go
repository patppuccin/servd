package config

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed servd-config.yaml
var ServdConfigTemplate string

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
	RootDir             string `yaml:"root_dir"`
	StartTimeoutSeconds int    `yaml:"start_timeout_seconds"`
	StopTimeoutSeconds  int    `yaml:"stop_timeout_seconds"`
	RestartPolicy       string `yaml:"restart_policy"`
	RestartDelaySeconds int    `yaml:"restart_delay_seconds"`
	MaxRestarts         int    `yaml:"max_restarts"`
}

type Logs struct {
	RootDir    string `yaml:"root_dir"`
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
	var templates map[string]string
	if runtime.GOOS == "windows" {
		programData := os.Getenv("ProgramData")
		if programData == "" {
			programData = "C:\\ProgramData"
		}
		baseDir := filepath.Join(programData, "servd")
		templates = map[string]string{
			"{{data_dir}}": baseDir,
			"{{logs_dir}}": filepath.Join(baseDir, "logs"),
			"{{cfg_dir}}":  baseDir,
			"{{run_dir}}":  baseDir,
		}
	} else {
		templates = map[string]string{
			"{{data_dir}}": "/var/lib/servd",
			"{{logs_dir}}": "/var/log/servd",
			"{{cfg_dir}}":  "/etc/servd",
			"{{run_dir}}":  "/var/run",
		}
	}

	expandPath := func(path string) (string, error) {
		if path == "" {
			return path, nil
		}

		for template, value := range templates {
			path = strings.ReplaceAll(path, template, value)
		}

		path = os.ExpandEnv(path)

		if len(path) > 0 && path[0] == '~' {
			homeDir, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			if len(path) == 1 {
				path = homeDir
			} else if path[1] == '/' || path[1] == '\\' {
				path = filepath.Join(homeDir, path[2:])
			}
		}

		absPath, err := filepath.Abs(path)
		if err != nil {
			return "", err
		}
		return filepath.Clean(absPath), nil
	}

	var err error
	if c.Services.RootDir, err = expandPath(c.Services.RootDir); err != nil {
		return nil, fmt.Errorf("failed to expand services root_dir: %w", err)
	}
	if c.Logs.RootDir, err = expandPath(c.Logs.RootDir); err != nil {
		return nil, fmt.Errorf("failed to expand logs root_dir: %w", err)
	}
	if c.Manager.PidFile, err = expandPath(c.Manager.PidFile); err != nil {
		return nil, fmt.Errorf("failed to expand manager pid_file: %w", err)
	}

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

	return cfg.ExpandPaths()
}
