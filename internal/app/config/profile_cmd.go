package config

import (
	"strings"

	"github.com/bspippi1337/stressless/internal/ui"
)

func RunProfile(argv []string, style ui.Style) int {
	if len(argv) == 0 {
		style.Println(profileUsage())
		return 0
	}
	switch argv[0] {
	case "list":
		names, err := ListProfiles()
		if err != nil {
			style.Eprintln(style.Tag("fail"), err.Error())
			return 1
		}
		for _, n := range names {
			style.Println(n)
		}
		return 0

	case "show":
		if len(argv) < 2 {
			style.Eprintln(style.Tag("fail"), "profile show <name>")
			return 2
		}
		p, err := LoadProfile(argv[1])
		if err != nil {
			style.Eprintln(style.Tag("fail"), err.Error())
			return 1
		}
		style.Printf("name: %s\nbaseUrl: %s\ntimeout: %s\n", p.Name, p.BaseURL, p.Timeout)
		if len(p.Headers) > 0 {
			style.Println("headers:")
			for k, v := range p.Headers {
				style.Printf("  %s: %s\n", k, v)
			}
		}
		return 0

	case "set":
		if len(argv) < 3 {
			style.Eprintln(style.Tag("fail"), "profile set <name> key=value ...")
			return 2
		}
		name := argv[1]
		p, err := LoadProfile(name)
		if err != nil {
			p = &Profile{Name: name, Headers: map[string]string{}}
		}
		for _, kv := range argv[2:] {
			if !strings.Contains(kv, "=") {
				style.Eprintln(style.Tag("fail"), "Expected key=value:", kv)
				return 2
			}
			parts := strings.SplitN(kv, "=", 2)
			k, v := parts[0], parts[1]
			switch {
			case k == "baseUrl":
				p.BaseURL = v
			case k == "timeout":
				p.Timeout = v
			case strings.HasPrefix(k, "header."):
				if p.Headers == nil {
					p.Headers = map[string]string{}
				}
				p.Headers[strings.TrimPrefix(k, "header.")] = v
			default:
				style.Eprintln(style.Tag("fail"), "Unknown key:", k)
				return 2
			}
		}
		if err := SaveProfile(p); err != nil {
			style.Eprintln(style.Tag("fail"), err.Error())
			return 1
		}
		style.Println(style.Tag("ok"), "profile saved")
		return 0

	case "rm":
		if len(argv) < 2 {
			style.Eprintln(style.Tag("fail"), "profile rm <name>")
			return 2
		}
		if err := RemoveProfile(argv[1]); err != nil {
			style.Eprintln(style.Tag("fail"), err.Error())
			return 1
		}
		style.Println(style.Tag("ok"), "removed")
		return 0

	case "path":
		style.Println("config :", ConfigDir())
		style.Println("profiles:", ProfilesDir())
		style.Println("data   :", DataDir())
		style.Println("secrets:", SecretsPath())
		return 0

	default:
		style.Println(profileUsage())
		return 0
	}
}

func profileUsage() string {
	return strings.TrimSpace(`
profile:
  stressless profile list
  stressless profile show <name>
  stressless profile set <name> baseUrl=https://... timeout=10s header.Accept=...
  stressless profile rm <name>
  stressless profile path
`)
}
