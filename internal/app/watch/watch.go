package watch

import (
	"time"

	"github.com/bspippi1337/stressless/internal/app/httpx"
	"github.com/bspippi1337/stressless/internal/app/parse"
	"github.com/bspippi1337/stressless/internal/ui"
)

func Run(argv []string, style ui.Style) int {
	if len(argv) == 0 {
		style.Eprintln(style.Tag("fail"), "Usage: stressless watch -p <profile> <path> --every 2s")
		return 2
	}

	i := &parse.Intent{
		Method:  "GET",
		JSONOut: false,
		Query:   map[string]string{},
		Headers: map[string]string{},
		Timeout: 10 * time.Second,
	}

	every := 2 * time.Second
	var rest []string

	for idx := 0; idx < len(argv); idx++ {
		a := argv[idx]
		switch a {
		case "-p", "--profile":
			idx++
			if idx >= len(argv) {
				style.Eprintln(style.Tag("fail"), "Missing profile after -p")
				return 2
			}
			i.Profile = argv[idx]
		case "--every":
			idx++
			if idx >= len(argv) {
				style.Eprintln(style.Tag("fail"), "Missing duration after --every")
				return 2
			}
			d, err := time.ParseDuration(argv[idx])
			if err != nil {
				style.Eprintln(style.Tag("fail"), "Bad duration:", argv[idx])
				return 2
			}
			every = d
		default:
			rest = append(rest, a)
		}
	}

	if len(rest) < 1 {
		style.Eprintln(style.Tag("fail"), "Missing path")
		return 2
	}
	if i.Profile == "" {
		style.Eprintln(style.Tag("fail"), "watch requires -p <profile>")
		return 2
	}
	i.Path = rest[0]

	style.Println(style.Tag("info"), "watching", i.Path, "every", every.String())
	for {
		_ = httpx.RunIntent(i, style)
		time.Sleep(every)
	}
}
