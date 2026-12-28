package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type ui struct {
	in   *bufio.Reader
	out  io.Writer
	gone bool // no more answers are coming (the input was closed)
}

func newUI(in io.Reader, out io.Writer) *ui { return &ui{in: bufio.NewReader(in), out: out} }

func (u *ui) say(format string, a ...any) { fmt.Fprintf(u.out, format+"\n", a...) }

// ask shows a question; an empty answer means the default.
func (u *ui) ask(question, def string) string {
	if def != "" {
		q, colon := strings.CutSuffix(question, ":")
		question = q + " (Enter for " + def + ")"
		if colon {
			question += ":"
		}
	}
	fmt.Fprint(u.out, question+" ")
	line, err := u.in.ReadString('\n')
	if err != nil {
		u.gone = u.gone || line == ""
		fmt.Fprintln(u.out)
	}
	if line = strings.TrimSpace(line); line == "" {
		return def
	}
	return line
}

func (u *ui) yes(question string, def bool) bool {
	hint := " (y or n, Enter for no)"
	if def {
		hint = " (y or n, Enter for yes)"
	}
	for {
		switch strings.ToLower(u.ask(question+hint, "")) {
		case "y", "yes":
			return true
		case "n", "no":
			return false
		case "":
			return def && !u.gone // nobody there: don't take that as a yes
		}
		u.say("Please type y or n.")
	}
}
