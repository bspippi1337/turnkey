package ui

import (
	"bufio"
	"fmt"
	"os"
)

func Println(a ...any)                 { fmt.Println(a...) }
func Printf(format string, a ...any)   { fmt.Printf(format, a...) }
func Eprintln(a ...any)                { fmt.Fprintln(os.Stderr, a...) }

func PromptTTY(msg string) (string, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDONLY, 0)
	if err != nil {
		return "", err
	}
	defer tty.Close()

	fmt.Fprint(os.Stderr, msg)
	r := bufio.NewReader(tty)
	s, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s, nil
}

func IsTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
