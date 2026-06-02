package config

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestGenerateUnique(t *testing.T) {
	c1, err := generate()
	if err != nil {
		t.Fatal(err)
	}
	c2, err := generate()
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`^hotspotz-[a-z0-9]{4}$`)
	for _, c := range []Config{c1, c2} {
		if !re.MatchString(c.SSID) {
			t.Errorf("SSID %q doesn't match pattern", c.SSID)
		}
		if len(c.Password) != 12 {
			t.Errorf("password len %d, want 12", len(c.Password))
		}
		if c.Subnet == "" {
			t.Error("subnet empty")
		}
	}
	if c1.Password == c2.Password {
		t.Error("two generate() calls produced same password")
	}
}

func TestSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	want := Config{SSID: "hotspotz-test", Password: "abc123def456", Subnet: "192.168.50.0/24"}
	if err := saveTo(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := loadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLoadMissingGenerates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "config.json")

	c1, err := loadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if c1.SSID == "" || c1.Password == "" || c1.Subnet == "" {
		t.Errorf("generated config has empty fields: %+v", c1)
	}

	c2, err := loadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if c1 != c2 {
		t.Errorf("second load differs: got %+v, want %+v", c2, c1)
	}
}

func TestLoadMalformed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("not json"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := loadFrom(path)
	if err == nil {
		t.Error("expected error for malformed JSON, got nil")
	}
}
