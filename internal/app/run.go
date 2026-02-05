package app

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/bspippi1337/stressless/internal/app/auth"
	"github.com/bspippi1337/stressless/internal/app/config"
	"github.com/bspippi1337/stressless/internal/app/doctor"
	"github.com/bspippi1337/stressless/internal/app/explain"
	"github.com/bspippi1337/stressless/internal/app/httpx"
	"github.com/bspippi1337/stressless/internal/app/parse"
	"github.com/bspippi1337/stressless/internal/app/watch"
	"github.com/bspippi1337/stressless/internal/app/wizard"
	"github.com/bspippi1337/stressless/internal/ui"
)

//go:embed banner.txt
var banner string

func Run(argv []string) int {
	style := ui.DetectStyle()

	for len(argv) > 0 {
		switch argv[0] {
		case "--no-color":
			style.NoColor = true
			argv = argv[1:]
		case "--quiet":
			style.Quiet = true
			argv = argv[1:]
		default:
			goto flagsDone
		}
	}
flagsDone:

	if ui.IsTTY() && !style.Quiet {
		lines := strings.Split(strings.TrimRight(banner, "\n"), "\n")
		lines = ui.GradientLogo(style, lines)
		for _, ln := range lines {
			fmt.Println(ln)
		}
		fmt.Println(style.Dim("wizard-first • profile-driven • receipts via --explain"))
		fmt.Println()
	}

	if len(argv) == 0 || argv[0] == "-h" || argv[0] == "--help" {
		fmt.Println(usage(style))
		return 0
	}

	switch argv[0] {
	case "--version", "version":
		fmt.Println("stressless 0.1.0")
		return 0
	case "doctor":
		return doctor.Run(argv[1:], style)
	case "demo":
		return doctor.Demo(style)
	case "wizard":
		return wizard.Run(argv[1:], style)
	case "profile":
		return config.RunProfile(argv[1:], style)
	case "auth":
		return auth.Run(argv[1:], style)
	case "call":
		return httpx.RunCall(argv[1:], httpx.ModeCall, style)
	case "fetch":
		return httpx.RunCall(argv[1:], httpx.ModeFetch, style)
	case "watch":
		return watch.Run(argv[1:], style)
	case "explain":
		b, err := explain.ReadLast()
		if err != nil {
			style.Eprintln(style.Tag("fail"), err.Error())
			return 1
		}
		fmt.Println(string(b))
		return 0
	default:
		intent, err := parse.Smart(argv)
		if err != nil {
			style.Eprintln(style.Tag("fail"), err.Error())
			fmt.Println(usage(style))
			return 2
		}
		rc := httpx.RunIntent(intent, style)
		_ = explain.WriteLast(intent.Explain)
		return rc
	}
}

func usage(style ui.Style) string {
	return strings.TrimSpace(fmt.Sprintf(`
%s stressless

Usage:
  stressless [--no-color] [--quiet] <command>

Commands:
  wizard   <profile> <baseURL>
  auth     set|show <profile> bearer
  fetch    -p <profile> <path> [--query k=v] [--header k:v] [--json|--text] [--explain]
  call     -p <profile> <METHOD> <path> [--data BODY|--json-body BODY] [--out file] [--explain]
  watch    -p <profile> <path> --every 2s
  profile  list|show|set|rm|path
  doctor   environment checklist + fix hints
  explain  print last run receipts JSON
  demo     spinner/tag showcase
  version

Examples:
  stressless wizard github https://api.github.com
  stressless auth set github bearer
  stressless fetch -p github /users/octocat
  stressless call  -p github GET /users/octocat --explain
  stressless https://api.github.com GET /users/octocat --explain
`, style.Bold("Usage:")))
}
