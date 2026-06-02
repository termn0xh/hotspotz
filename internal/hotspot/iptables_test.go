package hotspot

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTmp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "ip_forward")
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatalf("writeTmp: %v", err)
	}
	return p
}

func readTmp(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("readTmp: %v", err)
	}
	return string(b)
}

func TestEnableForwardReadsAndWrites(t *testing.T) {
	p := writeTmp(t, "0\n")

	prior, err := enableForwardAt(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if prior != "0" {
		t.Errorf("prior = %q, want %q", prior, "0")
	}
	if got := readTmp(t, p); got != "1\n" {
		t.Errorf("file = %q, want %q", got, "1\n")
	}

	// Call again; prior should now be "1".
	prior2, err := enableForwardAt(p)
	if err != nil {
		t.Fatalf("unexpected error on second call: %v", err)
	}
	if prior2 != "1" {
		t.Errorf("prior2 = %q, want %q", prior2, "1")
	}
}

func TestRestoreForward(t *testing.T) {
	p := writeTmp(t, "1\n")

	if err := restoreForwardAt(p, "0"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := readTmp(t, p); got != "0\n" {
		t.Errorf("file = %q, want %q", got, "0\n")
	}

	// Empty prior defaults to "0".
	if err := restoreForwardAt(p, ""); err != nil {
		t.Fatalf("unexpected error on empty prior: %v", err)
	}
	if got := readTmp(t, p); got != "0\n" {
		t.Errorf("file after empty prior = %q, want %q", got, "0\n")
	}
}

func TestEnableForwardMissingFile(t *testing.T) {
	_, err := enableForwardAt("/nonexistent/path/ip_forward")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}
