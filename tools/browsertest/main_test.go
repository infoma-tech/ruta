// Package browsertest checks the showcase in headless Chrome: behaviour that
// lives in CSS and the runtime script, which the Go render tests cannot see.
// Run it with `make browser-test`.
package browsertest

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

var (
	showcaseURL string
	browserCtx  context.Context
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	stop, err := startShowcase()
	if err != nil {
		fmt.Fprintln(os.Stderr, "start showcase:", err)
		return 1
	}
	defer stop()

	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.WindowSize(1280, 900), chromedp.StartTimeout(2*time.Minute))
	opts = append(opts, visualAllocatorOptions()...)
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()
	ctx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()
	if err := chromedp.Do(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "start chrome:", err)
		return 1
	}
	browserCtx = ctx

	return m.Run()
}

func startShowcase() (func(), error) {
	root, err := filepath.Abs("../..")
	if err != nil {
		return nil, fmt.Errorf("repository root: %w", err)
	}
	dir, err := os.MkdirTemp("", "ruta-browsertest-")
	if err != nil {
		return nil, fmt.Errorf("temporary directory: %w", err)
	}
	removeDir := func() { _ = os.RemoveAll(dir) }
	bin := filepath.Join(dir, "showcase")
	build := exec.Command("go", "build", "-o", bin, "./cmd/showcase")
	build.Dir = root
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		removeDir()
		return nil, fmt.Errorf("build: %w", err)
	}

	addr, err := freeAddr()
	if err != nil {
		removeDir()
		return nil, err
	}
	srv := exec.Command(bin, "-addr", addr)
	srv.Stderr = os.Stderr
	if err := srv.Start(); err != nil {
		removeDir()
		return nil, fmt.Errorf("run: %w", err)
	}
	stop := func() { _ = srv.Process.Kill(); _ = srv.Wait(); removeDir() }

	showcaseURL = "http://" + addr + "/"
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := http.Get(showcaseURL); err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return stop, nil
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	stop()
	return nil, fmt.Errorf("showcase did not answer on %s", addr)
}

func freeAddr() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("free port: %w", err)
	}
	addr := l.Addr().String()
	if err := l.Close(); err != nil {
		return "", fmt.Errorf("free port: %w", err)
	}
	return addr, nil
}
