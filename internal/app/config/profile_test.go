package config

import "testing"

func TestPathsNotEmpty(t *testing.T) {
	if ConfigDir() == "" || DataDir() == "" || ProfilesDir() == "" || SecretsPath() == "" {
		t.Fatal("paths should not be empty")
	}
}
