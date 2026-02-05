package explain

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/bspippi1337/stressless/internal/app/config"
)

type Explain struct {
	Target    string            `json:"target,omitempty"`
	Profile   string            `json:"profile,omitempty"`
	Method    string            `json:"method,omitempty"`
	URL       string            `json:"url,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Timeout   string            `json:"timeout,omitempty"`
	Status    int               `json:"status,omitempty"`
	RespBytes int               `json:"respBytes,omitempty"`
	Note      string            `json:"note,omitempty"`
}

func lastPath() string {
	return filepath.Join(config.DataDir(), "last_explain.json")
}

func WriteLast(e *Explain) error {
	if e == nil {
		return nil
	}
	_ = os.MkdirAll(config.DataDir(), 0o755)
	b, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(lastPath(), b, 0o644)
}

func ReadLast() ([]byte, error) {
	return os.ReadFile(lastPath())
}
