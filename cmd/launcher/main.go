package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	apiBinaryName = "feruna-api.exe"
	webDirName    = "web"
	webPort       = "3000"
)

func main() {
	exePath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to determine executable path: %v\n", err)
		os.Exit(1)
	}

	baseDir := filepath.Dir(exePath)
	apiPath := filepath.Join(baseDir, apiBinaryName)
	webDir := filepath.Join(baseDir, webDirName)

	if err := ensureExists(apiPath); err != nil {
		fmt.Fprintf(os.Stderr, "launcher setup error: %v\n", err)
		os.Exit(1)
	}

	if err := ensureDir(webDir); err != nil {
		fmt.Fprintf(os.Stderr, "launcher setup error: %v\n", err)
		os.Exit(1)
	}

	apiCmd, apiDone, err := startAPI(apiPath, baseDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start API: %v\n", err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr:    ":" + webPort,
		Handler: newSPAHandler(webDir),
	}

	go func() {
		if serveErr := server.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "web server error: %v\n", serveErr)
		}
	}()

	fmt.Println("Feruna launcher is running")
	fmt.Println("Frontend:", "http://localhost:"+webPort)
	fmt.Println("API:", "http://localhost:8080")
	fmt.Println("Press Ctrl+C to stop both services")

	waitForShutdown(server, apiCmd, apiDone)
}

func ensureExists(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s not found", filepath.Base(path))
		}
		return err
	}

	if info.IsDir() {
		return fmt.Errorf("%s is a directory, expected a file", filepath.Base(path))
	}

	return nil
}

func ensureDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s not found", filepath.Base(path))
		}
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", filepath.Base(path))
	}

	return nil
}

func startAPI(apiPath, workingDir string) (*exec.Cmd, chan error, error) {
	cmd := exec.Command(apiPath)
	cmd.Dir = workingDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	return cmd, done, nil
}

func waitForShutdown(server *http.Server, apiCmd *exec.Cmd, apiDone chan error) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	fmt.Println("\nStopping Feruna launcher...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = server.Shutdown(ctx)

	if apiCmd.Process != nil {
		_ = apiCmd.Process.Signal(os.Interrupt)

		select {
		case <-apiDone:
		case <-time.After(3 * time.Second):
			_ = apiCmd.Process.Kill()
		}
	}
}

func newSPAHandler(webDir string) http.Handler {
	fileSystem := http.Dir(webDir)
	fileServer := http.FileServer(fileSystem)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestPath := strings.TrimPrefix(filepath.Clean(r.URL.Path), string(filepath.Separator))
		if requestPath == "." || requestPath == "" {
			http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
			return
		}

		localPath := filepath.Join(webDir, requestPath)
		if fileExists(localPath) {
			fileServer.ServeHTTP(w, r)
			return
		}

		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	})
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return !info.IsDir() || isIndexDir(path, info)
}

func isIndexDir(path string, info fs.FileInfo) bool {
	if !info.IsDir() {
		return false
	}

	_, err := os.Stat(filepath.Join(path, "index.html"))
	return err == nil
}
