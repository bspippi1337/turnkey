package parse

import (
	"errors"
	"strings"
	"time"

	"github.com/bspippi1337/stressless/internal/app/explain"
)

type Mode int

const (
	ModeCall Mode = iota
	ModeFetch
)

func Explicit(argv []string, mode Mode) (*Intent, error) {
	i := &Intent{
		Method:  "GET",
		Path:    "/",
		Query:   map[string]string{},
		Headers: map[string]string{},
		Timeout: 10 * time.Second,
		Explain: &explain.Explain{},
		JSONOut: true,
	}

	var rest []string
	for idx := 0; idx < len(argv); idx++ {
		a := argv[idx]
		switch a {
		case "-p", "--profile":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing profile name")
			}
			i.Profile = argv[idx]
		case "--base":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing base url")
			}
			i.BaseURL = argv[idx]
		case "--header":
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
		case "--query":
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
		case "--timeout":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing timeout")
			}
			d, err := time.ParseDuration(argv[idx])
			if err != nil {
				return nil, errors.New("bad timeout")
			}
			i.Timeout = d
		case "--out":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing out path")
			}
			i.OutPath = argv[idx]
		case "--text":
			i.JSONOut = false
		case "--json":
			i.JSONOut = true
		case "--data":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing data body")
			}
			i.DataBody = argv[idx]
		case "--json-body":
			idx++
			if idx >= len(argv) {
				return nil, errors.New("missing json body")
			}
			i.JSONBody = argv[idx]
		case "--explain":
			i.ExplainOn = true
		default:
			rest = append(rest, a)
		}
	}

	if mode == ModeCall {
		if len(rest) < 2 {
			return nil, errors.New("call requires: <METHOD> <PATH>")
		}
		i.Method = strings.ToUpper(rest[0])
		i.Path = rest[1]
	} else {
		if len(rest) < 1 {
			return nil, errors.New("fetch requires: <PATH>")
		}
		i.Method = "GET"
		i.Path = rest[0]
	}

	i.ensure()
	return i, nil
}
