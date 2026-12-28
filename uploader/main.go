// Journey uploader: sends what the Fight Notes add-on wrote down to a Journey page.
// Copyright (C) 2026 the Fight Notes authors. License: GPL-3.0, see LICENSE.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const version = "0.2.0"

const usage = `Journey uploader ` + version + `

  setup      ask the questions, install the add-on, send once
  run        look every two minutes and send what's new
  send       send everything once, now
  status     show the settings and how it's going
  uninstall  remove it (your saved notes stay)

With no command it shows a menu, or starts the setup the first time.
`

func main() {
	args := os.Args[1:]
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	// Windows: a window for the ones that ask something. Nothing at all for "run".
	ownWindow := openConsole(cmd)
	code := dispatch(cmd, newUI(os.Stdin, os.Stdout))
	if cmd == "" || ownWindow {
		u := newUI(os.Stdin, os.Stdout)
		u.say("")
		u.ask("Press Enter to close.", "")
	}
	os.Exit(code)
}

func dispatch(cmd string, u *ui) int {
	d, err := ownDir()
	if err != nil {
		u.say("Couldn't find your settings folder: %v", err)
		return 1
	}
	switch cmd {
	case "":
		if _, err := d.loadConfig(); err != nil {
			return setup(u, d)
		}
		return menu(u, d)
	case "setup":
		return setup(u, d)
	case "run":
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		return run(d, every(), stop)
	case "send":
		return sendNow(u, d)
	case "status":
		return status(u, d)
	case "uninstall":
		return uninstall(u, d)
	case "version", "--version", "-v":
		u.say("%s", version)
		return 0
	}
	fmt.Fprint(u.out, usage)
	if cmd == "help" || cmd == "--help" || cmd == "-h" || cmd == "/?" {
		return 0
	}
	return 2
}

// How often to look. The variable is for the tests.
func every() time.Duration {
	if t, err := time.ParseDuration(os.Getenv("JOURNEY_UPLOADER_EVERY")); err == nil && t >= 100*time.Millisecond {
		return t
	}
	return 2 * time.Minute
}
