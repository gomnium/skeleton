//go:build airsmoke

package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gomnium/gomnium/server"
	security "github.com/gomnium/skeleton/internal/auth"
	"github.com/gomnium/skeleton/models"
)

// Invoked only by Air's child entrypoint during TestAirHotReload. The database
// pool is a mock; these tests certify process/reload behavior, not PostgreSQL.
func TestAirServerProcess(t *testing.T) {
	if os.Getenv("SKELETON_AIR_FIXTURE") != "1" {
		t.Skip("Air child fixture only")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cfg, err := loadConfig("config/config.json")
	must(t, err)
	cfg.Database.Connections = nil
	cfg.Server.Port = 0
	db, _, err := sqlmock.New()
	must(t, err)
	defer db.Close()
	useTestAssets(t, &cfg)
	app, err := server.New(server.Options{Config: cfg, Databases: map[string]server.DatabaseResource{"main": {DB: db}}})
	must(t, err)
	defer func() {
		shutdown, release := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer release()
		must(t, app.Shutdown(shutdown))
	}()
	must(t, app.Init(ctx))
	client, err := models.NewClient(db, "postgres")
	must(t, err)
	sec, err := security.New(db, "http://127.0.0.1:8080", true)
	must(t, err)
	catalog := translationCatalog(sec, cfg)
	must(t, register(app, client, sec, cfg, &catalog))
	must(t, app.Start(ctx))
	fmt.Printf("AIR_SMOKE_READY %d %s %s\n", os.Getpid(), app.Address(), cfg.App.Version)
	<-ctx.Done()
	shutdown, release := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer release()
	must(t, app.Shutdown(shutdown))
	fmt.Printf("AIR_SMOKE_STOPPED %d\n", os.Getpid())
}

func TestAirHotReload(t *testing.T) {
	air := os.Getenv("AIR_BIN")
	if air == "" {
		air = filepath.Join("tmp", "bin", "air")
	}
	air, err := filepath.Abs(air)
	must(t, err)
	if _, err = os.Stat(air); err != nil {
		t.Fatal("install Air v1.67.4 or set AIR_BIN", err)
	}
	original, err := os.ReadFile("config/config.json")
	must(t, err)
	const probe = "air_probe.go"
	if _, err = os.Stat(probe); !os.IsNotExist(err) {
		t.Fatal("refusing to overwrite existing", probe)
	}
	defer func() { must(t, os.WriteFile("config/config.json", original, 0644)); must(t, os.Remove(probe)) }()
	toml, err := os.ReadFile(".air.toml")
	must(t, err)
	text := strings.Replace(string(toml), `cmd = "go build -o ./tmp/gomnium-skeleton ."`, `cmd = "go test -tags=airsmoke -c -o ./tmp/air-smoke-server ."`, 1)
	text = strings.Replace(text, `entrypoint = ["./tmp/gomnium-skeleton"]`, `entrypoint = ["./tmp/air-smoke-server", "-test.run=^TestAirServerProcess$"]`, 1)
	const config = "tmp/air-smoke.toml"
	must(t, os.WriteFile(config, []byte(text), 0600))
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, air, "-c", config)
	cmd.Env = append(os.Environ(), "SKELETON_AIR_FIXTURE=1")
	out, err := cmd.StdoutPipe()
	must(t, err)
	cmd.Stderr = cmd.Stdout
	must(t, cmd.Start())
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	stopped := false
	defer func() {
		if !stopped {
			_ = cmd.Process.Signal(os.Interrupt)
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				_ = cmd.Process.Kill()
				<-done
			}
		}
	}()
	lines := make(chan string, 2048)
	go func() {
		defer close(lines)
		scan := bufio.NewScanner(out)
		scan.Buffer(make([]byte, 65536), 1<<20)
		for scan.Scan() {
			lines <- scan.Text()
		}
	}()
	var logs strings.Builder
	stopPIDs := map[int]bool{}
	waitLine := func(fragment string) string {
		t.Helper()
		for {
			select {
			case line, ok := <-lines:
				if !ok {
					t.Fatalf("Air exited waiting for %s:\n%s", fragment, logs.String())
				}
				logs.WriteString(line + "\n")
				if start := strings.Index(line, "AIR_SMOKE_STOPPED "); start >= 0 {
					pid, e := strconv.Atoi(strings.TrimSpace(line[start+18:]))
					if e == nil {
						stopPIDs[pid] = true
					}
				}
				if strings.Contains(line, fragment) {
					return line
				}
			case <-ctx.Done():
				t.Fatalf("timeout waiting for %s:\n%s", fragment, logs.String())
			}
		}
	}
	ready := func() (int, string, string) {
		line := waitLine("AIR_SMOKE_READY ")
		line = line[strings.Index(line, "AIR_SMOKE_READY "):]
		parts := strings.Fields(line)
		if len(parts) != 4 {
			t.Fatal(line)
		}
		pid, e := strconv.Atoi(parts[1])
		must(t, e)
		return pid, parts[2], parts[3]
	}
	health := func(address string) {
		t.Helper()
		client := http.Client{Timeout: 2 * time.Second}
		response, e := client.Get("http://" + address + "/health/live")
		must(t, e)
		defer response.Body.Close()
		_, _ = io.Copy(io.Discard, response.Body)
		if response.StatusCode != 200 {
			t.Fatal(response.StatusCode)
		}
	}
	first, address, _ := ready()
	health(address)
	must(t, os.WriteFile(probe, []byte("package main\n// Air source rebuild probe.\n"), 0644))
	second, address, _ := ready()
	health(address)
	if second == first || !stopPIDs[first] {
		t.Fatal("Go reload did not gracefully retire old process")
	}
	changed := strings.Replace(string(original), `"version": "0.1.0"`, `"version": "0.1.0-air"`, 1)
	if changed == string(original) {
		t.Fatal("version fixture missing")
	}
	must(t, os.WriteFile("config/config.json", []byte(changed), 0644))
	third, address, version := ready()
	health(address)
	if third == second || !stopPIDs[second] || version != "0.1.0-air" {
		t.Fatal("JSON reload failed", version)
	}
	must(t, os.WriteFile(probe, []byte("package main\nthis is a compilation error\n"), 0644))
	waitLine("failed to build")
	health(address) // stop_on_error=false keeps the last successful child alive.
	must(t, os.WriteFile(probe, []byte("package main\n// Recovered after compile error.\n"), 0644))
	fourth, address, _ := ready()
	health(address)
	if fourth == third || !stopPIDs[third] {
		t.Fatal("compile recovery did not retire old process")
	}
	must(t, cmd.Process.Signal(os.Interrupt))
	waitLine(fmt.Sprintf("AIR_SMOKE_STOPPED %d", fourth))
	select {
	case err = <-done:
		must(t, err)
		stopped = true
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	// Each stopped fixture releases its actual ephemeral listener.
	listener, e := net.Listen("tcp", address)
	must(t, e)
	must(t, listener.Close())
	for _, pid := range []int{first, second, third, fourth} {
		if err = syscall.Kill(pid, 0); !errorsIsNoProcess(err) {
			t.Fatalf("orphan process %d: %v", pid, err)
		}
	}
	t.Log("Air v1.67.4: parsed configuration, initial build/start, Go and JSON reload, compile error/recovery, graceful stops, released port, no orphan children (mock SQL pool)")
}

func errorsIsNoProcess(err error) bool { return err == syscall.ESRCH }
