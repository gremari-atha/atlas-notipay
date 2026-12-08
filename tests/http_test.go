package tests

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// The harness owns its database/container and child processes. Assertions use
// HTTP; SQL only arranges fixture data, time, scheduling and fault injection.
func TestPublicSettingsPersistAcrossRestart(t *testing.T) {
	f := newIdentityFixture(t)
	c := newIdentityClient(t, f.server.URL)
	settings := c.call("GET", "/api/v1/public/settings", "", 200)
	data := settings["data"].(map[string]any)
	if data["rate_percent"] != "0.500000" || data["payment_expiry_seconds"] != float64(900) {
		t.Fatalf("initial tariff/expiry differ from spec: %v", data)
	}
	a := atlasAdmin(t, f)
	a.call("PUT", "/api/v1/admin/settings", `{"rate_percent":"0.75","payment_expiry_seconds":1200,"version":1,"reason":"Persist across database restart"}`, 200)
	f.restart()
	c.base = f.server.URL
	data = c.call("GET", "/api/v1/public/settings", "", 200)["data"].(map[string]any)
	if data["rate_percent"] != "0.750000" || data["payment_expiry_seconds"] != float64(1200) || data["version"] != float64(2) {
		t.Fatalf("restart reset persistent configuration: %v", data)
	}
}

func TestAPIAndWorkerReadinessIdentifyDependencyFailure(t *testing.T) {
	h := newHarness(t)
	api := h.start("api")
	worker := h.start("worker")
	if data := h.get(worker+"/health/ready", 200)["data"].(map[string]any); data["status"] != "idle" || data["service"] != "worker" {
		t.Fatalf("worker must be ready without provider work: %v", data)
	}
	h.stop("worker")
	h.get(api+"/api/health/ready", 200) // A worker outage is not an API outage.
	worker = h.start("worker")
	h.docker("stop", h.container)
	for _, endpoint := range []string{api + "/api/health/ready", worker + "/health/ready", api + "/api/v1/public/settings"} {
		failure := h.get(endpoint, 503)["error"].(map[string]any)
		if failure["code"] != "database_unavailable" || failure["request_id"] == "" {
			t.Fatalf("dependency error must be actionable without exposing secrets: %v", failure)
		}
		encoded, _ := json.Marshal(failure)
		if strings.Contains(string(encoded), "postgres://") {
			t.Fatal("error leaked a database URL")
		}
	}
	h.get(api+"/api/health/live", 200)
	h.get(worker+"/health/live", 200)
}

func TestUnknownAPIAndWrongMethodsUseConsistentJSONErrors(t *testing.T) {
	h := newHarness(t)
	api := h.start("api")
	for _, path := range []string{"/api", "/api/", "/api/v1/missing", "/api//missing"} {
		data := h.get(api+path, 404)["error"].(map[string]any)
		if data["code"] != "not_found" || data["message"] == "" || data["request_id"] == "" {
			t.Fatalf("bad error contract: %v", data)
		}
	}
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Post(api+"/api/v1/public/settings", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var body struct {
		Error struct {
			Code, Message string
			RequestID     string `json:"request_id"`
		}
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 405 || response.Header.Get("Allow") != "GET, HEAD" || body.Error.Code != "method_not_allowed" || body.Error.RequestID != response.Header.Get("X-Request-ID") {
		t.Fatalf("bad method error: status=%d body=%+v", response.StatusCode, body)
	}
}

type harness struct {
	t                              *testing.T
	container, databaseURL, binary string
	processes                      map[string]*exec.Cmd
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{t: t, container: "atlas-http-" + strings.ToLower(rand.Text()), processes: map[string]*exec.Cmd{}}
	h.binary = filepath.Join(t.TempDir(), "notipay")
	cmd := exec.Command("go", "build", "-race", "-o", h.binary, "./cmd/notipay")
	cmd.Dir = ".."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	password := rand.Text()
	h.docker("run", "--detach", "--name", h.container, "--publish", "127.0.0.1::5432", "--env", "POSTGRES_PASSWORD="+password, "--env", "POSTGRES_DB=notipay", "postgres:18.6-bookworm")
	t.Cleanup(func() {
		for mode := range h.processes {
			h.stop(mode)
		}
		h.docker("rm", "--force", "--volumes", h.container)
	})
	port := strings.TrimSpace(h.docker("port", h.container, "5432/tcp"))
	h.databaseURL = "postgres://postgres:" + password + "@" + port + "/notipay?sslmode=disable"
	h.waitDatabase()
	return h
}

func (h *harness) docker(args ...string) string {
	h.t.Helper()
	out, err := exec.Command("docker", args...).CombinedOutput()
	if err != nil {
		h.t.Fatalf("docker %s: %v\n%s", args[0], err, out)
	}
	return string(out)
}

func (h *harness) waitDatabase() {
	h.t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		conn, err := pgx.Connect(ctx, h.databaseURL)
		if err == nil {
			err = conn.Ping(ctx)
			_ = conn.Close(ctx)
		}
		cancel()
		if err == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	h.t.Fatal("PostgreSQL 18 did not become ready")
}

func (h *harness) sql(query string) {
	h.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, h.databaseURL)
	if err != nil {
		h.t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, query); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) start(mode string, env ...string) string {
	h.t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		h.t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()
	cmd := exec.Command(h.binary, mode)
	cmd.Env = append(os.Environ(), "DATABASE_URL="+h.databaseURL, "HTTP_ADDR="+addr)
	// Production subprocesses must never contact provider/cloud endpoints during
	// development tests, even if a fixture accidentally leaves active work behind.
	// Local HTTP fixtures still work; no provider endpoint override is exposed.
	cmd.Env = append(cmd.Env, "HTTP_PROXY=http://127.0.0.1:1", "HTTPS_PROXY=http://127.0.0.1:1", "NO_PROXY=localhost,127.0.0.1,::1")
	cmd.Env = append(cmd.Env, env...)
	log, err := os.Create(filepath.Join(h.t.TempDir(), mode+".log"))
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { _ = log.Close() })
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		h.t.Fatal(err)
	}
	h.processes[mode] = cmd
	url := "http://" + addr
	path := "/api/health/ready"
	if mode == "worker" {
		path = "/health/ready"
	}
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		res, err := client.Get(url + path)
		if err == nil {
			_ = res.Body.Close()
			if res.StatusCode == 200 {
				return url
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	contents, _ := os.ReadFile(log.Name())
	h.t.Fatalf("%s never ready: %s", mode, contents)
	return ""
}

func (h *harness) stop(mode string) {
	h.t.Helper()
	cmd := h.processes[mode]
	if cmd == nil {
		return
	}
	_ = cmd.Process.Signal(syscall.SIGTERM)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			h.t.Errorf("%s shutdown: %v", mode, err)
		}
	case <-time.After(10 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		h.t.Errorf("%s did not shut down gracefully", mode)
	}
	delete(h.processes, mode)
}

func (h *harness) get(url string, status int) map[string]any {
	h.t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		h.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != status || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		h.t.Fatalf("GET %s: expected JSON %d, got %d: %s", url, status, res.StatusCode, body)
	}
	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		h.t.Fatal(fmt.Errorf("JSON: %w", err))
	}
	return result
}
