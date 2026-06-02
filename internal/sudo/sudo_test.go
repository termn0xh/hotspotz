package sudo

import (
	"os"
	"testing"
)

func TestIsRoot(t *testing.T) {
	want := os.Geteuid() == 0
	if got := IsRoot(); got != want {
		t.Errorf("IsRoot() = %v, want %v", got, want)
	}
}

func TestEnsureRootWhenRoot(t *testing.T) {
	if !IsRoot() {
		t.Skip("not running as root")
	}
	if err := EnsureRoot(); err != nil {
		t.Errorf("EnsureRoot() returned error when already root: %v", err)
	}
}
