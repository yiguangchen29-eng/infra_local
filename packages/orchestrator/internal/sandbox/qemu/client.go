package qemu

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"

	"github.com/e2b-dev/infra/packages/shared/pkg/logger"
	"github.com/e2b-dev/infra/packages/shared/pkg/telemetry"
)

// Client is a QMP (QEMU Machine Protocol) client for controlling QEMU VMs
type Client struct {
	socketPath string
	conn       net.Conn
	mu         sync.Mutex
	connected  bool
}

// NewClient creates a new QMP client
func NewClient(socketPath string) *Client {
	return &Client{
		socketPath: socketPath,
	}
}

// qmpCommand represents a QMP command
type qmpCommand struct {
	Execute   string      `json:"execute"`
	Arguments interface{} `json:"arguments,omitempty"`
}

// qmpResponse represents a QMP response
type qmpResponse struct {
	Return json.RawMessage `json:"return,omitempty"`
	Error  *qmpError       `json:"error,omitempty"`
	Event  *qmpEvent       `json:"event,omitempty"`
	QMP    *qmpVersion     `json:"QMP,omitempty"`
}

// qmpError represents a QMP error
type qmpError struct {
	Class string `json:"class"`
	Desc  string `json:"desc"`
}

// qmpEvent represents a QMP event
type qmpEvent struct {
	Event     string          `json:"event"`
	Data      json.RawMessage `json:"data,omitempty"`
	Timestamp struct {
		Seconds      int64 `json:"seconds"`
		Microseconds int64 `json:"microseconds"`
	} `json:"timestamp"`
}

// qmpVersion represents QMP version info
type qmpVersion struct {
	Version struct {
		QEMU struct {
			Micro int `json:"micro"`
			Minor int `json:"minor"`
			Major int `json:"major"`
		} `json:"qemu"`
		Package string `json:"package"`
	} `json:"version"`
	Capabilities []string `json:"capabilities"`
}

// Connect establishes a connection to the QMP socket
func (c *Client) Connect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.connected {
		return nil
	}

	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", c.socketPath)
	if err != nil {
		return fmt.Errorf("failed to connect to QMP socket: %w", err)
	}
	c.conn = conn

	// Read the greeting
	decoder := json.NewDecoder(c.conn)
	var greeting qmpResponse
	if err := decoder.Decode(&greeting); err != nil {
		c.conn.Close()
		return fmt.Errorf("failed to read QMP greeting: %w", err)
	}

	if greeting.QMP == nil {
		c.conn.Close()
		return fmt.Errorf("invalid QMP greeting")
	}

	// Enter command mode with qmp_capabilities
	if err := c.executeUnlocked(ctx, "qmp_capabilities", nil); err != nil {
		c.conn.Close()
		return fmt.Errorf("failed to negotiate capabilities: %w", err)
	}

	c.connected = true
	return nil
}

// Close closes the QMP connection
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		c.connected = false
		return c.conn.Close()
	}
	return nil
}

// Execute sends a QMP command and waits for the response
func (c *Client) Execute(ctx context.Context, command string, args interface{}) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.executeUnlocked(ctx, command, args)
}

func (c *Client) executeUnlocked(ctx context.Context, command string, args interface{}) (json.RawMessage, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected to QMP")
	}

	cmd := qmpCommand{
		Execute:   command,
		Arguments: args,
	}

	// Set deadline from context
	if deadline, ok := ctx.Deadline(); ok {
		c.conn.SetDeadline(deadline)
	} else {
		c.conn.SetDeadline(time.Now().Add(30 * time.Second))
	}

	// Send command
	encoder := json.NewEncoder(c.conn)
	if err := encoder.Encode(cmd); err != nil {
		return nil, fmt.Errorf("failed to send QMP command: %w", err)
	}

	// Read response
	decoder := json.NewDecoder(c.conn)
	for {
		var resp qmpResponse
		if err := decoder.Decode(&resp); err != nil {
			return nil, fmt.Errorf("failed to read QMP response: %w", err)
		}

		// Skip events
		if resp.Event != nil {
			continue
		}

		if resp.Error != nil {
			return nil, fmt.Errorf("QMP error %s: %s", resp.Error.Class, resp.Error.Desc)
		}

		return resp.Return, nil
	}
}

// ensureConnected ensures the client is connected
func (c *Client) ensureConnected(ctx context.Context) error {
	c.mu.Lock()
	connected := c.connected
	c.mu.Unlock()

	if !connected {
		return c.Connect(ctx)
	}
	return nil
}

// Stop pauses the VM (equivalent to pressing pause button)
func (c *Client) Stop(ctx context.Context) error {
	ctx, span := tracer.Start(ctx, "qmp-stop")
	defer span.End()

	if err := c.ensureConnected(ctx); err != nil {
		return err
	}

	_, err := c.Execute(ctx, "stop", nil)
	if err != nil {
		return fmt.Errorf("failed to pause VM: %w", err)
	}

	telemetry.ReportEvent(ctx, "VM paused via QMP")
	return nil
}

// Cont resumes the VM
func (c *Client) Cont(ctx context.Context) error {
	ctx, span := tracer.Start(ctx, "qmp-cont")
	defer span.End()

	if err := c.ensureConnected(ctx); err != nil {
		return err
	}

	_, err := c.Execute(ctx, "cont", nil)
	if err != nil {
		return fmt.Errorf("failed to resume VM: %w", err)
	}

	telemetry.ReportEvent(ctx, "VM resumed via QMP")
	return nil
}

// Quit terminates QEMU
func (c *Client) Quit(ctx context.Context) error {
	ctx, span := tracer.Start(ctx, "qmp-quit")
	defer span.End()

	if err := c.ensureConnected(ctx); err != nil {
		return err
	}

	_, err := c.Execute(ctx, "quit", nil)
	if err != nil {
		logger.L().Warn(ctx, "QMP quit command failed (may be expected if VM already stopping)", zap.Error(err))
	}

	return nil
}

// QueryStatus returns the current VM status
func (c *Client) QueryStatus(ctx context.Context) (string, error) {
	ctx, span := tracer.Start(ctx, "qmp-query-status")
	defer span.End()

	if err := c.ensureConnected(ctx); err != nil {
		return "", err
	}

	result, err := c.Execute(ctx, "query-status", nil)
	if err != nil {
		return "", fmt.Errorf("failed to query status: %w", err)
	}

	var status struct {
		Status  string `json:"status"`
		Running bool   `json:"running"`
	}
	if err := json.Unmarshal(result, &status); err != nil {
		return "", fmt.Errorf("failed to parse status: %w", err)
	}

	telemetry.SetAttributes(ctx, attribute.String("vm.status", status.Status))
	return status.Status, nil
}

// SaveSnapshot saves the VM state to files
func (c *Client) SaveSnapshot(ctx context.Context, snapfilePath, memfilePath string) error {
	ctx, span := tracer.Start(ctx, "qmp-save-snapshot")
	defer span.End()

	if err := c.ensureConnected(ctx); err != nil {
		return err
	}

	// For QEMU, we use migrate command to save state
	// migrate "exec:cat > memfile" saves memory
	// We also need to save device state

	// Start migration to file
	migrateArgs := map[string]interface{}{
		"uri": fmt.Sprintf("exec:cat > %s", memfilePath),
	}

	_, err := c.Execute(ctx, "migrate", migrateArgs)
	if err != nil {
		return fmt.Errorf("failed to start migration: %w", err)
	}

	// Wait for migration to complete
	for {
		result, err := c.Execute(ctx, "query-migrate", nil)
		if err != nil {
			return fmt.Errorf("failed to query migration status: %w", err)
		}

		var status struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal(result, &status); err != nil {
			return fmt.Errorf("failed to parse migration status: %w", err)
		}

		switch status.Status {
		case "completed":
			telemetry.ReportEvent(ctx, "snapshot saved via QMP migration")
			return nil
		case "failed", "cancelled":
			return fmt.Errorf("migration %s", status.Status)
		default:
			// Still in progress
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(100 * time.Millisecond):
				continue
			}
		}
	}
}

// LoadSnapshot loads VM state from files
func (c *Client) LoadSnapshot(ctx context.Context, snapfilePath, memfilePath string) error {
	ctx, span := tracer.Start(ctx, "qmp-load-snapshot")
	defer span.End()

	if err := c.ensureConnected(ctx); err != nil {
		return err
	}

	// For QEMU, we use migrate-incoming to restore state
	migrateArgs := map[string]interface{}{
		"uri": fmt.Sprintf("exec:cat %s", memfilePath),
	}

	_, err := c.Execute(ctx, "migrate-incoming", migrateArgs)
	if err != nil {
		return fmt.Errorf("failed to load snapshot: %w", err)
	}

	telemetry.ReportEvent(ctx, "snapshot loaded via QMP")
	return nil
}

// SetVNCPassword sets the VNC password (if VNC is enabled)
func (c *Client) SetVNCPassword(ctx context.Context, password string) error {
	if err := c.ensureConnected(ctx); err != nil {
		return err
	}

	args := map[string]interface{}{
		"password": password,
	}

	_, err := c.Execute(ctx, "set_password", args)
	return err
}

// HumanMonitorCommand sends a command to the human monitor
func (c *Client) HumanMonitorCommand(ctx context.Context, cmd string) (string, error) {
	if err := c.ensureConnected(ctx); err != nil {
		return "", err
	}

	args := map[string]interface{}{
		"command-line": cmd,
	}

	result, err := c.Execute(ctx, "human-monitor-command", args)
	if err != nil {
		return "", err
	}

	var response string
	if err := json.Unmarshal(result, &response); err != nil {
		return "", err
	}

	return response, nil
}
