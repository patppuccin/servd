package config

import (
	_ "embed"
	"fmt"
)

//go:embed service-config.yaml
var ServiceConfigTemplate string

type ServiceConfig struct {
	// Required fields
	Name    string `yaml:"name"`
	Command string `yaml:"command"` // e.g., "/usr/bin/postgres"

	// Optional fields
	DisplayName string   `yaml:"display_name,omitempty"` // Human-readable name
	Description string   `yaml:"description,omitempty"`  // Service description
	Args        []string `yaml:"args,omitempty"`         // Command arguments
	WorkingDir  string   `yaml:"working_dir,omitempty"`  // Working directory
	Env         []string `yaml:"env,omitempty"`          // Environment variables (KEY=VALUE format)

	// Restart policy (optional, for future use)
	RestartPolicy string `yaml:"restart_policy,omitempty"` // "always", "on-failure", "never"
	RestartDelay  string `yaml:"restart_delay,omitempty"`  // e.g., "5s"
	MaxRestarts   int    `yaml:"max_restarts,omitempty"`   // 0 = unlimited
}

func LoadServiceConfig(serviceName string) (ServiceConfig, error) {
	switch serviceName {
	case "pwsh-service":
		return ServiceConfig{
			Name:        "pwsh-service",
			DisplayName: "PowerShell Service",
			Description: "Test service that writes to log every 5 seconds",
			Command:     "pwsh",
			Args:        []string{"-ExecutionPolicy", "Bypass", "-File", "D:\\03-Playground\\example-service-pwsh\\demo-service.ps1"},
			WorkingDir:  "D:\\03-Playground\\example-service-pwsh",
			Env: []string{
				"SERVICE_NAME=demo-service",
				"SERVD_MANAGED=true",
			},
			RestartPolicy: "always",
			RestartDelay:  "5s",
			MaxRestarts:   3,
		}, nil

	case "python-service":
		return ServiceConfig{
			Name:        "python-service",
			DisplayName: "Python Test Service",
			Description: "Test Python service that writes to log every 5 seconds",
			Command:     "python",
			Args:        []string{"D:\\03-Playground\\example-service-pwsh\\python-service.py"},
			WorkingDir:  "D:\\03-Playground\\example-service-pwsh",
			Env: []string{
				"SERVICE_NAME=python-service",
				"SERVD_MANAGED=true",
				"PYTHONUNBUFFERED=1", // Important: disable Python buffering
			},
			RestartPolicy: "always",
			RestartDelay:  "5s",
			MaxRestarts:   3,
		}, nil

	default:
		return ServiceConfig{}, fmt.Errorf("unknown service: %s", serviceName)
	}
}

// type ServiceConfig struct {
// 	Name        string
// 	DisplayName string
// 	Description string
// 	Type        string
// 	Enabled     bool

// 	Execution struct {
// 		Command    string
// 		Args       []string
// 		WorkingDir string
// 		User       string
// 		Group      string
// 		Shell      string
// 		Env        map[string]string
// 	}

// 	Restart struct {
// 		Policy       string
// 		MaxRetries   int
// 		Backoff      string
// 		DelaySeconds int
// 	}

// 	Health struct {
// 		Type             string
// 		Interval         int
// 		Timeout          int
// 		HTTPURL          string
// 		HTTPMethod       string
// 		HTTPCode         int
// 		HTTPExpect       string
// 		TCPHost          string
// 		TCPPort          int
// 		Command          string
// 		Args             []string
// 		FilePath         string
// 		ExpectedExitCode int
// 	}

// 	Logging struct {
// 		StdoutFile   string
// 		StderrFile   string
// 		CombinedFile string

// 		MaxSizeMB  int
// 		MaxBackups int
// 		MaxAgeDays int
// 		Compress   bool
// 	}

// 	Dependencies []string
// 	Hooks        struct {
// 		PreStart  string
// 		PostStart string
// 		PreStop   string
// 		PostStop  string
// 		Timeout   int
// 	}

// 	Limits struct {
// 		CPUPercent int
// 		MemoryMB   int
// 		MaxFiles   int
// 	}

// 	Notifications struct {
// 		WebhookURLs []string
// 		Events      []string
// 		Command     string
// 	}
// }
