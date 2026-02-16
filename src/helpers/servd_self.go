package helpers

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/patppuccin/servd/src/config"
)

func GetManagerStat(cfgPath string) (installed bool, running bool) {
	installed = isServiceInstalled()
	running = isServiceRunning(cfgPath)
	return installed, running
}

func isServiceInstalled() bool {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("sc", "query", "servd")
		return cmd.Run() == nil
	case "darwin":
		_, err := os.Stat("/Library/LaunchDaemons/dev.servd.plist")
		return err == nil
	case "linux":
		_, err := os.Stat("/etc/systemd/system/servd.service")
		return err == nil
	default:
		return false
	}
}

func isServiceRunning(cfgPath string) bool {

	if cfgPath == "" {
		cfgPath = config.GetConfigFilePath()
	}

	cfg, err := config.GetConfig(cfgPath)
	if err != nil {
		return false
	}

	pidFile := cfg.Manager.PidFile

	data, err := os.ReadFile(pidFile)
	if err != nil {
		return false
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return false
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	return process.Signal(syscall.Signal(0)) == nil
}
