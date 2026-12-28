package main

import (
	"fmt"
	"os"
	"time"
)

// run is the copy that stays: a look every two minutes, until it's stopped or its settings are gone.
func run(d dir, every time.Duration, stop <-chan os.Signal) int {
	if _, err := d.loadConfig(); err != nil {
		fmt.Println("Not set up yet: run the setup first.")
		return 0
	}
	var release func()
	if !waitFor(3*time.Second, func() (ok bool) { release, ok = d.tryLock(); return ok }) {
		fmt.Println("It's already running.")
		return 0
	}
	defer release()
	os.Remove(d.path("stop"))
	tell := func(text string) {
		fmt.Println(text)
		d.log(text)
	}
	tell("Started")
	defer tell("Stopped")
	last := ""
	for {
		res, err := d.once(false)
		switch {
		case err != nil && err.Error() != last: // the same trouble is written down once
			last = err.Error()
			tell(last + " (trying again every " + every.String() + ")")
		case err == nil && res.Posted:
			last = ""
			tell(fmt.Sprintf("Sent %s, %d new", count(res.Lines), res.Added))
		case err == nil:
			last = ""
		}
		for next := time.Now().Add(every); time.Now().Before(next); {
			select {
			case <-stop:
				return 0
			case <-time.After(min(time.Second, time.Until(next))):
			}
			if _, err := os.Stat(d.path("stop")); err == nil {
				return 0
			}
			if _, err := os.Stat(d.path("settings.json")); os.IsNotExist(err) {
				return 0
			}
		}
	}
}
