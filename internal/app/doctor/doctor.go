package doctor

import (
	"os"
	"os/exec"

	"github.com/bspippi1337/stressless/internal/app/config"
	"github.com/bspippi1337/stressless/internal/ui"
)

func Run(_ []string, style ui.Style) int {
	sp := ui.NewSpinner(style, "scanning environment…")
	sp.Start()

	cmds := []string{"sh", "tar", "curl", "openssl", "git", "go"}
	type row struct{ name string; ok bool }
	var rows []row
	for _, c := range cmds {
		_, err := exec.LookPath(c)
		rows = append(rows, row{c, err == nil})
	}

	sp.StopOK("done")

	style.Println(style.Tag("info"), "paths:")
	style.Println("  config :", config.ConfigDir())
	style.Println("  profiles:", config.ProfilesDir())
	style.Println("  data   :", config.DataDir())
	style.Println("  secrets:", config.SecretsPath())
	style.Println()

	style.Println(style.Tag("info"), "commands:")
	for _, r := range rows {
		if r.ok {
			style.Println("  -", r.name+":", "OK")
		} else {
			style.Println("  -", r.name+":", "missing")
		}
	}

	style.Println()
	if _, err := os.Stat("/data/data/com.termux"); err == nil {
		style.Println(style.Tag("info"), "termux: detected")
	}

	style.Println()
	style.Println(style.Tag("info"), "fix hints:")
	style.Println("  Termux: pkg install -y git golang curl tar openssl")
	style.Println("  macOS:  brew install go curl openssl@3")
	style.Println("  Linux:  install go + curl + openssl via your package manager")
	return 0
}

func Demo(style ui.Style) int {
	sp := ui.NewSpinner(style, "sprinkling unicorn dust…")
	sp.Start()
	sp.StopOK("angel farts deployed")
	style.Println(style.Tag("ok"), "ok tag")
	style.Println(style.Tag("warn"), "warn tag")
	style.Println(style.Tag("fail"), "fail tag")
	style.Println(style.Tag("info"), "info tag")
	return 0
}
