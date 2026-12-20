package ai

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// RuntimeStatus reports the state of the local llama-server sidecar.
type RuntimeStatus struct {
	State          string `json:"state"` // stopped | starting | ready | unavailable
	BinaryPath     string `json:"binary_path"`
	BinaryFound    bool   `json:"binary_found"`
	ActiveModelID  string `json:"active_model_id"`
	Endpoint       string `json:"endpoint"`
	InstalledCount int    `json:"installed_models_count"`
	Message        string `json:"message"`
}

// RuntimeManager manages a local llama.cpp llama-server subprocess bound strictly to 127.0.0.1.
type RuntimeManager struct {
	runtimeDir string
	models     *ModelManager
	log        *slog.Logger

	mu          sync.Mutex
	cmd         *exec.Cmd
	endpoint    string
	activeModel string
	state       string
	binaryPath  string
	lastUsed    time.Time
}

// NewRuntimeManager constructs a RuntimeManager without auto-starting any process.
func NewRuntimeManager(runtimeDir string, models *ModelManager, log *slog.Logger) *RuntimeManager {
	_ = os.MkdirAll(runtimeDir, 0o755)
	rm := &RuntimeManager{
		runtimeDir: runtimeDir,
		models:     models,
		log:        log,
		state:      "stopped",
	}
	rm.binaryPath = rm.findBinary()
	if rm.binaryPath == "" {
		rm.state = "unavailable"
	}
	return rm
}

// SetCustomEndpoint overrides the endpoint (used in tests with httptest.Server).
func (r *RuntimeManager) SetCustomEndpoint(endpoint string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.endpoint = endpoint
	if endpoint != "" {
		r.state = "ready"
	} else {
		r.state = "stopped"
	}
}

// Endpoint returns the active loopback URL if ready, or empty string otherwise.
func (r *RuntimeManager) Endpoint() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state != "ready" {
		return ""
	}
	r.lastUsed = time.Now()
	return r.endpoint
}

// Status returns the current runtime status snapshot.
func (r *RuntimeManager) Status() RuntimeStatus {
	r.mu.Lock()
	defer r.mu.Unlock()

	installed := 0
	if r.models != nil {
		for _, m := range r.models.ListCatalog() {
			if m.Installed {
				installed++
			}
		}
	}

	msg := "Local llama-server is ready."
	switch r.state {
	case "unavailable":
		msg = "llama-server binary not found; using grounded deterministic offline mode."
	case "stopped":
		if installed == 0 {
			msg = "No GGUF model downloaded yet; using grounded deterministic offline mode."
		} else {
			msg = "Local model installed and idle (starts on demand)."
		}
	case "starting":
		msg = "Starting local llama-server..."
	}

	return RuntimeStatus{
		State:          r.state,
		BinaryPath:     r.binaryPath,
		BinaryFound:    r.binaryPath != "",
		ActiveModelID:  r.activeModel,
		Endpoint:       r.endpoint,
		InstalledCount: installed,
		Message:        msg,
	}
}

// Start launches llama-server bound strictly to 127.0.0.1 on an ephemeral port.
func (r *RuntimeManager) Start(ctx context.Context, modelID string) error {
	r.mu.Lock()
	if r.state == "ready" && r.activeModel == modelID && r.endpoint != "" {
		r.lastUsed = time.Now()
		r.mu.Unlock()
		return nil
	}
	bin := r.findBinary()
	if bin == "" {
		r.state = "unavailable"
		r.mu.Unlock()
		return fmt.Errorf("llama-server executable not found in %s or PATH", r.runtimeDir)
	}
	r.binaryPath = bin
	r.mu.Unlock()

	spec, ok := r.models.FindModel(modelID)
	if !ok || !spec.Installed {
		return fmt.Errorf("model %q is not installed locally", modelID)
	}

	r.Stop()

	port, err := pickFreeLoopbackPort()
	if err != nil {
		return err
	}
	endpoint := fmt.Sprintf("http://127.0.0.1:%d", port)

	cmd := exec.CommandContext(
		ctx,
		bin,
		"-m", spec.LocalPath,
		"--host", "127.0.0.1",
		"--port", fmt.Sprintf("%d", port),
		"-c", "4096",
	)

	r.mu.Lock()
	r.state = "starting"
	r.endpoint = endpoint
	r.activeModel = modelID
	r.cmd = cmd
	r.mu.Unlock()

	if err := cmd.Start(); err != nil {
		r.mu.Lock()
		r.state = "stopped"
		r.cmd = nil
		r.endpoint = ""
		r.mu.Unlock()
		return fmt.Errorf("start llama-server: %w", err)
	}

	if err := waitHealthy(ctx, endpoint+"/health", 25*time.Second); err != nil {
		r.Stop()
		return fmt.Errorf("llama-server health check failed: %w", err)
	}

	r.mu.Lock()
	r.state = "ready"
	r.lastUsed = time.Now()
	r.mu.Unlock()

	if r.log != nil {
		r.log.Info("llama-server ready", "model", modelID, "endpoint", endpoint)
	}
	return nil
}

// Stop terminates any running llama-server subprocess cleanly.
func (r *RuntimeManager) Stop() {
	r.mu.Lock()
	cmd := r.cmd
	r.cmd = nil
	r.endpoint = ""
	r.activeModel = ""
	if r.binaryPath == "" {
		r.state = "unavailable"
	} else {
		r.state = "stopped"
	}
	r.mu.Unlock()

	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}
}

func (r *RuntimeManager) findBinary() string {
	candidates := []string{
		filepath.Join(r.runtimeDir, "llama-server.exe"),
		filepath.Join(r.runtimeDir, "llama-server"),
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	for _, name := range []string{"llama-server.exe", "llama-server"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func pickFreeLoopbackPort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("pick loopback port: %w", err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

func waitHealthy(ctx context.Context, url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		resp, err := client.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(350 * time.Millisecond)
	}
	return fmt.Errorf("timed out waiting for %s", url)
}
