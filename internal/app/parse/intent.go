package parse

import (
	"errors"
	"strings"
	"time"

	"github.com/bspippi1337/stressless/internal/app/explain"
)

type Intent struct {
	Profile  string
	BaseURL  string
	Method   string
	Path     string
	Query    map[string]string
	Headers  map[string]string
	Timeout  time.Duration
	JSONBody string
	DataBody string

	OutPath   string
	JSONOut   bool
	ExplainOn bool
	Explain   *explain.Explain
}

func (i *Intent) ensure() {
	if i.Query == nil {
		i.Query = map[string]string{}
	}
	if i.Headers == nil {
		i.Headers = map[string]string{}
	}
	if i.Timeout == 0 {
		i.Timeout = 10 * time.Second
	}
	if i.Explain == nil {
		i.Explain = &explain.Explain{}
	}
	i.Explain.Method = i.Method
	i.Explain.Profile = i.Profile
	i.Explain.Target = i.BaseURL
	i.Explain.Headers = i.Headers
	i.Explain.Timeout = i.Timeout.String()
}

func isMethod(s string) bool {
	switch strings.ToUpper(s) {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return true
	default:
		return false
	}
}

func looksLikeTarget(s string) bool {
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return true
	}
	return strings.Contains(s, ".") && !strings.Contains(s, "/")
}

var ErrUsage = errors.New("usage")
