package config

import (
	"os"
	"path/filepath"
)

func ConfigDir() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "stressless")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "stressless")
}

func DataDir() string {
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "stressless")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "stressless")
}

func ProfilesDir() string { return filepath.Join(ConfigDir(), "profiles") }
func SecretsPath() string { return filepath.Join(DataDir(), "secrets.json") }
