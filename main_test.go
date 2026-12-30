package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSetupFailureStopsMain builds butze and checks that it does not run the
// command when it cannot create its directories: it must print nothing to
// stdout and exit with a failure.
func TestSetupFailureStopsMain(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "butze")
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	home := filepath.Join(dir, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	// A file where the ~/.local directory should be makes setup fail.
	if err := os.WriteFile(filepath.Join(home, ".local"), []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	cmd := exec.Command(bin, "image", "list")
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatalf("butze exited 0 when setup failed; stdout:\n%s", stdout.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("butze wrote to stdout when setup failed:\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "failed to setup machine") {
		t.Errorf("stderr does not report the setup failure:\n%s", stderr.String())
	}
}
