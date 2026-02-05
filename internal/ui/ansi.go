package ui

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Style struct {
	NoColor bool
	Quiet   bool
}

func DetectStyle() Style {
	s := Style{}
	if os.Getenv("NO_COLOR") != "" {
		s.NoColor = true
	}
	if !IsTTY() {
		s.NoColor = true
	}
	return s
}

func (s Style) Wrap(code, txt string) string {
	if s.NoColor {
		return txt
	}
	return "\x1b[" + code + "m" + txt + "\x1b[0m"
}

func (s Style) Bold(txt string) string { return s.Wrap("1", txt) }
func (s Style) Dim(txt string) string  { return s.Wrap("2", txt) }
func (s Style) C(code, txt string) string { return s.Wrap(code, txt) }

func (s Style) Tag(tag string) string {
	switch tag {
	case "info":
		return s.C("36;1", "[info]")
	case "ok":
		return s.C("32;1", "[ok]")
	case "warn":
		return s.C("33;1", "[warn]")
	case "fail":
		return s.C("31;1", "[fail]")
	default:
		return s.C("37;1", "["+tag+"]")
	}
}

func (s Style) Println(a ...any) {
	if s.Quiet {
		return
	}
	fmt.Println(a...)
}
func (s Style) Printf(format string, a ...any) {
	if s.Quiet {
		return
	}
	fmt.Printf(format, a...)
}
func (s Style) Eprintln(a ...any) { fmt.Fprintln(os.Stderr, a...) }

type Spinner struct {
	style Style
	label string
	stop  chan struct{}
}

func NewSpinner(style Style, label string) *Spinner {
	return &Spinner{style: style, label: label, stop: make(chan struct{})}
}

func (sp *Spinner) Start() {
	if sp.style.Quiet || !IsTTY() {
		return
	}
	go func() {
		frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		i := 0
		for {
			select {
			case <-sp.stop:
				return
			default:
				f := frames[i%len(frames)]
				i++
				fmt.Fprintf(os.Stderr, "\r\x1b[2K%s %s", sp.style.C("35;1", f), sp.style.Dim(sp.label))
				time.Sleep(80 * time.Millisecond)
			}
		}
	}()
}

func (sp *Spinner) StopOK(msg string) {
	sp.stopNow()
	if sp.style.Quiet {
		return
	}
	if IsTTY() {
		fmt.Fprintf(os.Stderr, "\r\x1b[2K%s %s\n", sp.style.Tag("ok"), msg)
	} else {
		sp.style.Eprintln(sp.style.Tag("ok"), msg)
	}
}

func (sp *Spinner) StopFail(msg string) {
	sp.stopNow()
	if sp.style.Quiet {
		return
	}
	if IsTTY() {
		fmt.Fprintf(os.Stderr, "\r\x1b[2K%s %s\n", sp.style.Tag("fail"), msg)
	} else {
		sp.style.Eprintln(sp.style.Tag("fail"), msg)
	}
}

func (sp *Spinner) stopNow() {
	select {
	case <-sp.stop:
	default:
		close(sp.stop)
	}
	if IsTTY() {
		fmt.Fprint(os.Stderr, "\r\x1b[2K")
	}
}

func GradientLogo(style Style, lines []string) []string {
	if style.NoColor {
		return lines
	}
	truecolor := strings.Contains(strings.ToLower(os.Getenv("COLORTERM")), "truecolor") ||
		strings.Contains(strings.ToLower(os.Getenv("TERM")), "24bit")
	out := make([]string, 0, len(lines))
	for i, ln := range lines {
		if truecolor {
			r := 255 - (i*7)%120
			g := 60 + (i*5)%140
			b := 255 - (i*3)%90
			out = append(out, fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", r, g, b, ln))
		} else {
			c := 201 + (i*3)%40
			out = append(out, fmt.Sprintf("\x1b[38;5;%dm%s\x1b[0m", c, ln))
		}
	}
	return out
}
