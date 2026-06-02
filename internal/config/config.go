package config

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
)

const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

type Config struct {
	SSID     string `json:"ssid"`
	Password string `json:"password"`
	Subnet   string `json:"subnet"`
}

func randString(n int) (string, error) {
	b := make([]byte, n)
	for i := range b {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[idx.Int64()]
	}
	return string(b), nil
}

func generate() (Config, error) {
	suffix, err := randString(4)
	if err != nil {
		return Config{}, err
	}
	pass, err := randString(12)
	if err != nil {
		return Config{}, err
	}
	return Config{
		SSID:     "hotspotz-" + suffix,
		Password: pass,
		Subnet:   "192.168.50.0/24",
	}, nil
}

// Path returns the config file path, respecting the real user when running under sudo.
func Path() (string, error) {
	home, err := resolveHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "hotspotz", "config.json"), nil
}

func resolveHome() (string, error) {
	// Under sudo, HOME is root's home; SUDO_USER is the invoking user.
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
		u, err := user.Lookup(sudoUser)
		if err != nil {
			return "", err
		}
		return u.HomeDir, nil
	}
	return os.UserHomeDir()
}

func Load() (Config, error) {
	p, err := Path()
	if err != nil {
		return Config{}, err
	}
	return loadFrom(p)
}

func Save(c Config) error {
	p, err := Path()
	if err != nil {
		return err
	}
	return saveTo(p, c)
}

func loadFrom(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		c, err := generate()
		if err != nil {
			return Config{}, err
		}
		if err := saveTo(path, c); err != nil {
			return Config{}, err
		}
		return c, nil
	}
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, err
	}
	return c, nil
}

func saveTo(path string, c Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	// 0600: file contains plaintext password
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	// Best-effort chown when running under sudo so the real user can edit the
	// file without sudo. If lookup fails, leave root-owned — config still works
	// but user may need sudo to edit.
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
		if u, err := user.Lookup(sudoUser); err == nil {
			uid, _ := strconv.Atoi(u.Uid)
			gid, _ := strconv.Atoi(u.Gid)
			_ = os.Chown(dir, uid, gid)
			_ = os.Chown(path, uid, gid)
		}
	}
	return nil
}
