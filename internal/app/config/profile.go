package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Profile struct {
	Name    string            `json:"name"`
	BaseURL string            `json:"baseUrl"`
	Headers map[string]string `json:"headers,omitempty"`
	Timeout string            `json:"timeout,omitempty"`
}

func (p *Profile) TimeoutDuration() time.Duration {
	if p.Timeout == "" {
		return 10 * time.Second
	}
	d, err := time.ParseDuration(p.Timeout)
	if err != nil {
		return 10 * time.Second
	}
	return d
}

func LoadProfile(name string) (*Profile, error) {
	path := filepath.Join(ProfilesDir(), name+".json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Profile
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, err
	}
	if p.Name == "" {
		p.Name = name
	}
	if p.Headers == nil {
		p.Headers = map[string]string{}
	}
	if p.BaseURL == "" {
		return nil, errors.New("profile missing baseUrl")
	}
	return &p, nil
}

func SaveProfile(p *Profile) error {
	if p.Name == "" {
		return errors.New("profile name required")
	}
	if p.BaseURL == "" {
		return errors.New("baseUrl required")
	}
	if err := os.MkdirAll(ProfilesDir(), 0o755); err != nil {
		return err
	}
	path := filepath.Join(ProfilesDir(), p.Name+".json")
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func ListProfiles() ([]string, error) {
	dir := ProfilesDir()
	_ = os.MkdirAll(dir, 0o755)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasSuffix(n, ".json") {
			out = append(out, strings.TrimSuffix(n, ".json"))
		}
	}
	sort.Strings(out)
	return out, nil
}

func RemoveProfile(name string) error {
	return os.Remove(filepath.Join(ProfilesDir(), name+".json"))
}
