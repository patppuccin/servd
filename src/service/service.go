// src/service/service.go
package service

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"

	svc "github.com/kardianos/service"
	"github.com/patppuccin/servd/src/config"
)

// ServiceWrapper wraps an arbitrary command as a service
type ServiceWrapper struct {
	serviceName string
	config      config.ServiceConfig
	cmd         *exec.Cmd
	ctx         context.Context
	cancel      context.CancelFunc
}

// Start is called by kardianos/service when the service starts
func (w *ServiceWrapper) Start(s svc.Service) error {
	w.ctx, w.cancel = context.WithCancel(context.Background())

	// Build the command
	w.cmd = exec.CommandContext(w.ctx, w.config.Command, w.config.Args...)
	w.cmd.Dir = w.config.WorkingDir
	w.cmd.Env = append(os.Environ(), w.config.Env...)

	// Forward stdout/stderr
	w.cmd.Stdout = os.Stdout
	w.cmd.Stderr = os.Stderr

	// Start the process (non-blocking)
	if err := w.cmd.Start(); err != nil {
		return err
	}

	// Monitor process in background
	go w.monitor()

	return nil
}

// Stop is called by kardianos/service when the service stops
func (w *ServiceWrapper) Stop(s svc.Service) error {
	if w.cancel != nil {
		w.cancel() // Cancel context
	}

	if w.cmd == nil || w.cmd.Process == nil {
		return nil
	}

	// Platform-specific graceful shutdown attempt
	if runtime.GOOS != "windows" {
		// Unix/Linux/macOS: Try SIGTERM first
		if err := w.cmd.Process.Signal(syscall.SIGTERM); err == nil {
			// Wait with timeout for graceful shutdown
			done := make(chan error, 1)
			go func() {
				done <- w.cmd.Wait()
			}()

			select {
			case <-done:
				return nil
			case <-time.After(30 * time.Second):
				// Timeout - fall through to force kill
			}
		}
	}

	// Windows or graceful shutdown failed - force kill
	return w.cmd.Process.Kill()
}

// monitor waits for process to exit
func (w *ServiceWrapper) monitor() {
	w.cmd.Wait()
	// Process exited - kardianos/service handles restart if configured
}

// Run is called from main.go when invoked as __svc_exec__
func Run(serviceName string) {
	// Load service config
	cfg, err := config.LoadServiceConfig(serviceName)
	if err != nil {
		os.Stderr.WriteString("Failed to load service config: " + err.Error() + "\n")
		os.Exit(1)
	}

	// Create wrapper
	wrapper := &ServiceWrapper{
		serviceName: serviceName,
		config:      cfg,
	}

	// Setup kardianos/service config
	svcConfig := &svc.Config{
		Name:        serviceName,
		DisplayName: cfg.DisplayName,
		Description: cfg.Description,
		Arguments:   []string{"__svc_exec__", serviceName},
		Option: svc.KeyValue{
			"LogOutput": true, // Enable platform logging
		},
	}

	// Create service
	s, err := svc.New(wrapper, svcConfig)
	if err != nil {
		os.Stderr.WriteString("Failed to create service: " + err.Error() + "\n")
		os.Exit(1)
	}

	// Run blocks until service stops
	if err := s.Run(); err != nil {
		os.Stderr.WriteString("Service error: " + err.Error() + "\n")
		os.Exit(1)
	}
}
