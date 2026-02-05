package wizard

import (
	"net/url"
	"strings"

	"github.com/bspippi1337/stressless/internal/app/config"
	"github.com/bspippi1337/stressless/internal/ui"
)

func Run(argv []string, style ui.Style) int {
	if len(argv) < 2 {
		style.Eprintln(style.Tag("fail"), "Usage: stressless wizard <profile> <baseURL>")
		return 2
	}
	name := argv[0]
	base := strings.TrimSpace(argv[1])

	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" {
		style.Eprintln(style.Tag("fail"), "Invalid baseURL. Example: https://api.github.com")
		return 2
	}

	p := &config.Profile{
		Name:    name,
		BaseURL: strings.TrimRight(base, "/"),
		Headers: map[string]string{"Accept": "application/json"},
		Timeout: "10s",
	}

	if err := config.SaveProfile(p); err != nil {
		style.Eprintln(style.Tag("fail"), err.Error())
		return 1
	}
	style.Println(style.Tag("ok"), "profile saved:", name)
	style.Println(style.Tag("info"), "next: stressless auth set", name, "bearer")
	return 0
}
