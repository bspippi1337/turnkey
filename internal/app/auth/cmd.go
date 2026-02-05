package auth

import (
	"strings"

	"github.com/bspippi1337/stressless/internal/ui"
)

func Run(argv []string, style ui.Style) int {
	if len(argv) == 0 {
		style.Println(strings.TrimSpace(`
auth:
  stressless auth set <profile> bearer
  stressless auth show <profile>
`))
		return 0
	}

	switch argv[0] {
	case "set":
		if len(argv) < 3 || argv[2] != "bearer" {
			style.Eprintln(style.Tag("fail"), "Usage: stressless auth set <profile> bearer")
			return 2
		}
		profile := argv[1]
		token, err := ui.PromptTTY("Paste bearer token: ")
		if err != nil {
			style.Eprintln(style.Tag("fail"), err.Error())
			return 1
		}
		token = strings.TrimSpace(token)
		if token == "" {
			style.Eprintln(style.Tag("fail"), "Empty token.")
			return 2
		}
		if err := SetBearer(profile, token); err != nil {
			style.Eprintln(style.Tag("fail"), err.Error())
			return 1
		}
		style.Println(style.Tag("ok"), "token stored")
		return 0

	case "show":
		if len(argv) < 2 {
			style.Eprintln(style.Tag("fail"), "Usage: stressless auth show <profile>")
			return 2
		}
		profile := argv[1]
		if _, ok := GetBearer(profile); ok {
			style.Println("bearer: set (env overrides file)")
			return 0
		}
		style.Println("bearer: not set")
		return 0

	default:
		style.Eprintln(style.Tag("fail"), "Unknown auth command.")
		return 2
	}
}
