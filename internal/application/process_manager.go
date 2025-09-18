package application

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
	"time"

	"piki-pomodoro/internal/domain"
)

// ProcessManager manages process lifecycle and inter-process communication
type ProcessManager struct {
	appStateManager *domain.AppStateManager
	pidFilePath     string
	lockFilePath    string
}

// NewProcessManager creates a new process manager
func NewProcessManager(appStateManager *domain.AppStateManager, pidFilePath, lockFilePath string) *ProcessManager {
	return &ProcessManager{
		appStateManager: appStateManager,
		pidFilePath:     pidFilePath,
		lockFilePath:    lockFilePath,
	}
}

// ProcessInfo contains information about a running process
type ProcessInfo struct {
	PID       int                 `json:"pid"`
	State     domain.ProcessState `json:"state"`
	StartTime time.Time           `json:"start_time"`
	IsRunning bool                `json:"is_running"`
}

// StartProcess starts the application as a background process
func (pm *ProcessManager) StartProcess() error {
	// Check if process is already running
	if pm.IsProcessRunning() {
		existingPID := pm.appStateManager.GetProcessID()
		return domain.ErrProcessAlreadyRunningError(existingPID)
	}

	// Create lock file
	if err := pm.createLockFile(); err != nil {
		return fmt.Errorf("failed to create lock file: %w", err)
	}

	// Get current process PID
	currentPID := os.Getpid()

	// Save PID to file
	if err := pm.savePIDFile(currentPID); err != nil {
		pm.removeLockFile() // Clean up lock file on error
		return fmt.Errorf("failed to save PID file: %w", err)
	}

	// Update app state
	pm.appStateManager.SetProcessID(currentPID)

	return nil
}

// StopProcess stops the background process
func (pm *ProcessManager) StopProcess(force bool) error {
	// Get process PID
	pid := pm.appStateManager.GetProcessID()
	if pid == 0 {
		return domain.ErrNoActiveSessionError() // No process running
	}

	// Find the process
	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("failed to find process: %w", err)
	}

	// Send appropriate signal
	var signal os.Signal
	if force {
		signal = syscall.SIGKILL
	} else {
		signal = syscall.SIGTERM
	}

	if err := process.Signal(signal); err != nil {
		return fmt.Errorf("failed to send signal to process: %w", err)
	}

	// Wait for process to exit (with timeout)
	if !force {
		timeout := 5 * time.Second
		if err := pm.waitForProcessExit(pid, timeout); err != nil {
			// If graceful shutdown failed, force kill
			if err := process.Signal(syscall.SIGKILL); err != nil {
				return fmt.Errorf("failed to force kill process: %w", err)
			}
		}
	}

	// Clean up process state
	pm.cleanupProcessState()

	return nil
}

// IsProcessRunning checks if the application process is currently running
func (pm *ProcessManager) IsProcessRunning() bool {
	pid := pm.appStateManager.GetProcessID()
	if pid == 0 {
		return false
	}

	return pm.isProcessAlive(pid)
}

// GetProcessInfo returns information about the current process
func (pm *ProcessManager) GetProcessInfo() (*ProcessInfo, error) {
	pid := pm.appStateManager.GetProcessID()
	if pid == 0 {
		return &ProcessInfo{
			PID:       0,
			State:     domain.ProcessStateStopped,
			IsRunning: false,
		}, nil
	}

	isRunning := pm.isProcessAlive(pid)
	state := domain.ProcessStateRunning
	if !isRunning {
		state = domain.ProcessStateStopped
	}

	return &ProcessInfo{
		PID:       pid,
		State:     state,
		IsRunning: isRunning,
	}, nil
}

// SendSignal sends a signal to the running process
func (pm *ProcessManager) SendSignal(signal os.Signal) error {
	pid := pm.appStateManager.GetProcessID()
	if pid == 0 {
		return domain.ErrNoActiveSessionError()
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("failed to find process: %w", err)
	}

	if err := process.Signal(signal); err != nil {
		return fmt.Errorf("failed to send signal: %w", err)
	}

	return nil
}

// CleanupStaleProcess cleans up stale process state from previous runs
func (pm *ProcessManager) CleanupStaleProcess() error {
	// Check if PID file exists
	if _, err := os.Stat(pm.pidFilePath); os.IsNotExist(err) {
		return nil // No PID file, nothing to clean up
	}

	// Read PID from file
	pidData, err := os.ReadFile(pm.pidFilePath)
	if err != nil {
		return fmt.Errorf("failed to read PID file: %w", err)
	}

	pid, err := strconv.Atoi(string(pidData))
	if err != nil {
		// Invalid PID file, remove it
		os.Remove(pm.pidFilePath)
		return nil
	}

	// Check if process is still running
	if !pm.isProcessAlive(pid) {
		// Process is not running, clean up stale files
		pm.cleanupProcessState()
		return nil
	}

	// Process is still running
	pm.appStateManager.SetProcessID(pid)
	return domain.ErrProcessAlreadyRunningError(pid)
}

// HandleGracefulShutdown handles graceful shutdown signals
func (pm *ProcessManager) HandleGracefulShutdown() error {
	// This would be called from signal handlers
	// Save any in-progress session state

	// Clean up process state
	pm.cleanupProcessState()

	return nil
}

// GetPIDFilePath returns the path to the PID file
func (pm *ProcessManager) GetPIDFilePath() string {
	return pm.pidFilePath
}

// GetLockFilePath returns the path to the lock file
func (pm *ProcessManager) GetLockFilePath() string {
	return pm.lockFilePath
}

// SetupSignalHandlers sets up signal handlers for graceful shutdown
func (pm *ProcessManager) SetupSignalHandlers() error {
	// This would typically set up signal handlers for SIGINT, SIGTERM, etc.
	// Implementation would depend on the specific signal handling library used

	// For now, this is a placeholder that indicates where signal handling would go
	return nil
}

// Private helper methods

// createLockFile creates a lock file to prevent multiple instances
func (pm *ProcessManager) createLockFile() error {
	// Check if lock file already exists
	if _, err := os.Stat(pm.lockFilePath); err == nil {
		// Lock file exists, check if process is still running
		lockData, err := os.ReadFile(pm.lockFilePath)
		if err == nil {
			if pid, err := strconv.Atoi(string(lockData)); err == nil {
				if pm.isProcessAlive(pid) {
					return domain.ErrProcessAlreadyRunningError(pid)
				}
			}
		}
		// Process not running, remove stale lock file
		os.Remove(pm.lockFilePath)
	}

	// Create new lock file with current PID
	currentPID := os.Getpid()
	lockContent := strconv.Itoa(currentPID)

	if err := os.WriteFile(pm.lockFilePath, []byte(lockContent), 0644); err != nil {
		return fmt.Errorf("failed to write lock file: %w", err)
	}

	return nil
}

// removeLockFile removes the lock file
func (pm *ProcessManager) removeLockFile() error {
	if err := os.Remove(pm.lockFilePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove lock file: %w", err)
	}
	return nil
}

// savePIDFile saves the process PID to a file
func (pm *ProcessManager) savePIDFile(pid int) error {
	pidContent := strconv.Itoa(pid)
	if err := os.WriteFile(pm.pidFilePath, []byte(pidContent), 0644); err != nil {
		return fmt.Errorf("failed to write PID file: %w", err)
	}
	return nil
}

// removePIDFile removes the PID file
func (pm *ProcessManager) removePIDFile() error {
	if err := os.Remove(pm.pidFilePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove PID file: %w", err)
	}
	return nil
}

// isProcessAlive checks if a process with the given PID is running
func (pm *ProcessManager) isProcessAlive(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// Send signal 0 to check if process exists
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

// waitForProcessExit waits for a process to exit with a timeout
func (pm *ProcessManager) waitForProcessExit(pid int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		if !pm.isProcessAlive(pid) {
			return nil // Process has exited
		}
		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("process %d did not exit within %v", pid, timeout)
}

// cleanupProcessState cleans up all process-related state and files
func (pm *ProcessManager) cleanupProcessState() {
	// Clear app state
	pm.appStateManager.SetProcessID(0)

	// Remove files
	pm.removePIDFile()
	pm.removeLockFile()
}

// IPCManager handles inter-process communication
type IPCManager struct {
	processManager *ProcessManager
}

// NewIPCManager creates a new IPC manager
func NewIPCManager(processManager *ProcessManager) *IPCManager {
	return &IPCManager{
		processManager: processManager,
	}
}

// SendMessage sends a message to the running process
func (ipc *IPCManager) SendMessage(message string) error {
	if !ipc.processManager.IsProcessRunning() {
		return domain.ErrNoActiveSessionError()
	}

	// This is a placeholder for IPC implementation
	// Real implementation might use:
	// - Unix domain sockets
	// - Named pipes
	// - Signals with shared memory
	// - TCP sockets on localhost

	return fmt.Errorf("IPC not implemented yet")
}

// ReceiveMessage receives a message from another process
func (ipc *IPCManager) ReceiveMessage() (string, error) {
	// Placeholder for IPC message reception
	return "", fmt.Errorf("IPC not implemented yet")
}

// CheckProcessHealth checks if the running process is healthy
func (ipc *IPCManager) CheckProcessHealth() error {
	if !ipc.processManager.IsProcessRunning() {
		return domain.ErrNoActiveSessionError()
	}

	// Send a health check signal and wait for response
	// This would be implemented based on the chosen IPC mechanism

	return nil
}

// ProcessMonitor monitors the health of the running process
type ProcessMonitor struct {
	processManager *ProcessManager
	checkInterval  time.Duration
	stopChan       chan bool
}

// NewProcessMonitor creates a new process monitor
func NewProcessMonitor(processManager *ProcessManager, checkInterval time.Duration) *ProcessMonitor {
	return &ProcessMonitor{
		processManager: processManager,
		checkInterval:  checkInterval,
		stopChan:       make(chan bool),
	}
}

// Start starts the process monitoring
func (pm *ProcessMonitor) Start() {
	go pm.monitorLoop()
}

// Stop stops the process monitoring
func (pm *ProcessMonitor) Stop() {
	pm.stopChan <- true
}

// monitorLoop runs the monitoring loop
func (pm *ProcessMonitor) monitorLoop() {
	ticker := time.NewTicker(pm.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			pm.checkProcess()
		case <-pm.stopChan:
			return
		}
	}
}

// checkProcess checks if the process is still healthy
func (pm *ProcessMonitor) checkProcess() {
	if !pm.processManager.IsProcessRunning() {
		// Process has died, clean up state
		pm.processManager.cleanupProcessState()
	}
}

// DaemonManager handles process daemonization
type DaemonManager struct {
	processManager *ProcessManager
}

// NewDaemonManager creates a new daemon manager
func NewDaemonManager(processManager *ProcessManager) *DaemonManager {
	return &DaemonManager{
		processManager: processManager,
	}
}

// Daemonize detaches the process from the terminal
func (dm *DaemonManager) Daemonize() error {
	// This is a simplified daemonization process
	// Real implementation would handle:
	// - Fork and exit parent
	// - Create new session
	// - Change working directory
	// - Close file descriptors
	// - Redirect stdout/stderr to log file

	// For now, this is a placeholder
	return nil
}

// IsDaemon checks if the current process is running as a daemon
func (dm *DaemonManager) IsDaemon() bool {
	// Check if process is detached from terminal
	// This would check for parent process, controlling terminal, etc.
	return false
}