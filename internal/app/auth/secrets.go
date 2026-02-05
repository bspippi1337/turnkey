package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/bspippi1337/stressless/internal/app/config"
)

type Secrets struct {
	Bearer map[string]string `json:"bearer,omitempty"`
}

func load() (*Secrets, error) {
	path := config.SecretsPath()
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Secrets{Bearer: map[string]string{}}, nil
		}
		return nil, err
	}
	var s Secrets
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	if s.Bearer == nil {
		s.Bearer = map[string]string{}
	}
	return &s, nil
}

func save(s *Secrets) error {
	path := config.SecretsPath()
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

func envKey(profile string) string {
	p := strings.ToUpper(profile)
	p = strings.ReplaceAll(p, "-", "_")
	return "STRESSLESS_TOKEN_" + p
}

func GetBearer(profile string) (string, bool) {
	if v := os.Getenv(envKey(profile)); v != "" {
		return v, true
	}
	s, err := load()
	if err != nil {
		return "", false
	}
	t := s.Bearer[profile]
	if t == "" {
		return "", false
	}
	return t, true
}

func SetBearer(profile, token string) error {
	if profile == "" {
		return errors.New("profile required")
	}
	s, err := load()
	if err != nil {
		return err
	}
	if s.Bearer == nil {
		s.Bearer = map[string]string{}
	}
	s.Bearer[profile] = token
	return save(s)
}
