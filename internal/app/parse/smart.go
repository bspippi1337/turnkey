package parse

import (
	"errors"
	"strings"
	"time"

	"github.com/bspippi1337/stressless/internal/app/explain"
)

func Smart(argv []string) (*Intent, error) {
	i := &Intent{
		Method:  "GET",
		Path:    "/",
		Query:   map[string]string{},
		Headers: map[string]string{},
		Timeout: 10 * time.Second,
		Explain: &explain.Explain{},
		JSONOut: true,
	}

	for idx := 0; idx < len(argv); idx++ {
		a := argv[idx]
		switch {
		case a == "--explain":
			i.ExplainOn = true
		case a == "--json":
			i.JSONOut = true
		case a == "--text":
			i.JSONOut = false
		case a == "-p" || a == "--profile":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing profile after -p")
			}
			i.Profile = argv[idx]
		case a == "--base":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing base url")
			}
			i.BaseURL = argv[idx]
		case a == "--timeout":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing timeout value")
			}
			d, err := time.ParseDuration(argv[idx])
			if err != nil {
				return nil, errors.New("bad timeout")
			}
			i.Timeout = d
		case a == "--header":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing header value")
			}
			kv := argv[idx]
			parts := strings.SplitN(kv, ":", 2)
			if len(parts) != 2 {
				return nil, errors.New("header must be k:v")
			}
			i.Headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		case a == "--query":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing query value")
			}
			kv := argv[idx]
			parts := strings.SplitN(kv, "=", 2)
			if len(parts) != 2 {
				return nil, errors.New("query must be k=v")
			}
			i.Query[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		case isMethod(a):
			i.Method = strings.ToUpper(a)
		case strings.HasPrefix(a, "/") || strings.HasPrefix(a, "http://") || strings.HasPrefix(a, "https://"):
			if looksLikeTarget(a) {
				i.BaseURL = strings.TrimRight(a, "/")
			} else if strings.HasPrefix(a, "http") {
				i.Path = a
			} else {
				i.Path = a
			}
		default:
			if i.BaseURL == "" && looksLikeTarget(a) {
				i.BaseURL = strings.TrimRight(a, "/")
			} else if i.Profile == "" && i.BaseURL == "" {
				i.Profile = a
			} else if i.Path == "/" && strings.Contains(a, "/") {
				i.Path = "/" + strings.TrimLeft(a, "/")
			}
		}
	}

	if i.Profile == "" && i.BaseURL == "" && i.Path == "/" {
		return nil, errors.New("could not infer target/profile/path")
	}
	i.ensure()
	return i, nil
}
