package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func plain(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) })
}

var errNoAnswer = errors.New("no answer")

// questions asks for the address, the name and the key. Enter keeps what was there.
func questions(u *ui, c *config) error {
	for {
		a, err := cleanAddress(u.ask("The page's address:", c.Address))
		if u.gone {
			return errNoAnswer
		}
		if err != nil {
			u.say("  Sorry, %v.", err)
			continue
		}
		if openToOthers(a) {
			u.say("  Careful: with http:// (no s) others on the way can read what you send.")
			u.say("  Use https:// if the page has it. It's fine if you reach the page over a private VPN.")
			if !u.yes("  Use it anyway?", false) {
				if u.gone {
					return errNoAnswer
				}
				continue
			}
		}
		c.Address = a
		break
	}
	for {
		p := u.ask("Your player name on the page (ask whoever runs it):", c.Player)
		if u.gone {
			return errNoAnswer
		}
		if p == "" || len(p) > 64 || !plain(p) {
			u.say("  Sorry, a name is needed (at most 64 letters).")
			continue
		}
		c.Player = p
		break
	}
	for {
		q := "Key, if you were given one (Enter for none):"
		if c.Key != "" {
			q = "Key (Enter keeps the one you have, - removes it):"
		}
		k := u.ask(q, "")
		if u.gone {
			return errNoAnswer
		}
		if k == "-" {
			c.Key = ""
		} else if strings.ContainsFunc(k, func(r rune) bool { return r < 32 || r > 126 }) || len(k) > 500 {
			u.say("  Sorry, that can't be a key.")
			continue
		} else if k != "" {
			c.Key = k
		}
		return nil
	}
}

func chooseFolder(u *ui, now string) string {
	found := findFolders()
	if now != "" && isDir(now) {
		rest := []string{now}
		for _, f := range found {
			if !sameFile(f, now) {
				rest = append(rest, f)
			}
		}
		found = rest
	}
	if len(found) == 1 {
		u.say("Found WildStar's folder:\n  %s", found[0])
		return found[0]
	}
	if len(found) > 1 {
		u.say("Found WildStar more than once:")
		for i, f := range found {
			u.say("  %d  %s", i+1, f)
		}
		for !u.gone {
			n, err := strconv.Atoi(u.ask("Which one do you play?", "1"))
			if err == nil && n >= 1 && n <= len(found) {
				return found[n-1]
			}
			u.say("  Please type one of the numbers.")
		}
		return found[0]
	}
	u.say("Couldn't find WildStar's folder. The game makes it the first time you play.")
	if runtime.GOOS == "windows" {
		u.say("It's usually %%APPDATA%%\\NCSOFT\\WildStar.")
	} else {
		u.say("It's inside the bottle or prefix the game runs in: drive_c/users/<name>/AppData/Roaming/NCSOFT/WildStar.")
		u.say("The bottle's own folder is fine too.")
	}
	for !u.gone {
		s := u.ask("Paste the folder here, or press Enter to skip:", "")
		if s == "" {
			break
		}
		home, _ := os.UserHomeDir()
		if f, ok := folderFrom(expandPercent(s), runtime.GOOS, home); ok {
			u.say("  Found it: %s", f)
			return f
		}
		u.say("  WildStar's folder isn't there.")
	}
	return ""
}

// expandPercent fills in %APPDATA% and %USERPROFILE%, as Windows shows them in paths.
func expandPercent(s string) string {
	for _, v := range []string{"APPDATA", "USERPROFILE"} {
		value := os.Getenv(v)
		if i := strings.Index(strings.ToUpper(s), "%"+v+"%"); i >= 0 && value != "" {
			s = s[:i] + value + s[i+len(v)+2:]
		}
	}
	return s
}

func setup(u *ui, d dir) int {
	c, _ := d.loadConfig()
	u.say("Journey uploader setup")
	u.say("It sends your WildStar notes (levels, quests, places, fights) to your Journey page.")
	u.say("")
	first := true
	addonReady := false
	for {
		if err := questions(u, &c); err != nil {
			u.say("\nStopped: there was no answer.")
			if first {
				u.say("Nothing was changed.")
			}
			return 1
		}
		if first {
			first = false
			u.say("")
			c.Folder = chooseFolder(u, c.Folder)
			if c.Folder != "" {
				before, wrote, err := installAddon(c.Folder)
				addonReady = err == nil
				switch {
				case err != nil:
					u.say("The add-on couldn't be put in: %v.", err)
				case wrote && before != "":
					u.say("Updated the Fight Notes add-on from %s to %s.", before, ourAddon())
				case wrote:
					u.say("Installed the Fight Notes add-on %s.", ourAddon())
				default:
					u.say("The Fight Notes add-on is there already (%s).", before)
				}
				if wrote {
					u.say("If the game is open, close it and start it again.")
				}
			}
		}
		if err := d.saveConfig(c); err != nil {
			u.say("Couldn't save the settings: %v", err)
			return 1
		}
		u.say("\nTrying the page...")
		res, err := d.once(true)
		if err == nil {
			if res.Lines > 0 {
				u.say("IT WORKED: sent %s, %d of them new.", count(res.Lines), res.Added)
			} else {
				u.say("IT WORKED: the page answered. There are no notes to send yet.")
			}
			break
		}
		u.say("NOT YET: %s", err)
		var pe *pageError
		if !errors.As(err, &pe) || !pe.answers || !u.yes("Change your answers?", false) {
			u.say("Your settings are saved, and it can try again later.")
			break
		}
		u.say("")
	}

	u.say("")
	code := 0
	if u.yes("Start it with the computer, so your notes are sent by themselves?", true) {
		if err := startWithComputer(d); err != nil {
			u.say("That didn't work: %v", err)
			u.say("You can still open this program and choose \"Send now\".")
			code = 1
		} else if waitFor(8*time.Second, d.running) {
			u.say("Done. It's running now and looks for new notes every two minutes.")
			u.say("You can delete the file you downloaded; it keeps its own copy.")
		} else {
			u.say("Done. It starts the next time you log in.")
		}
	} else {
		d.stopRunning()
		if err := startupOff(d); err != nil {
			u.say("Couldn't take it out of start-up: %v", err)
		}
		u.say("Fine. Open this program and choose \"Send now\" when you want to send.")
	}
	u.say("")
	switch {
	case c.Folder == "":
		u.say("Next: play WildStar once, then open this program again and choose \"Change the settings\",")
		u.say("so it can put the add-on in.")
	case addonReady:
		u.say("Next: play. Type /fn in the game's chat to see that the add-on is on.")
		u.say("The game saves the notes when you log out (or type /reloadui).")
	}
	return code
}

func startWithComputer(d dir) error {
	if !d.stopRunning() {
		return errors.New("the copy that's running doesn't stop; restart the computer and try again")
	}
	exe, err := d.installProgram()
	if err != nil {
		return fmt.Errorf("couldn't copy the program: %w", err)
	}
	return startupOn(d, exe)
}

func sendNow(u *ui, d dir) int {
	if _, err := d.loadConfig(); err != nil {
		u.say("Not set up yet: run the setup first.")
		return 1
	}
	res, err := d.once(true)
	switch {
	case err != nil:
		u.say("NOT SENT: %s", err)
		return 1
	case res.Files == 0:
		u.say("The page answered, but there are no notes yet. Play, then log out so the game saves them.")
	default:
		u.say("IT WORKED: sent %s, %d of them new.", count(res.Lines), res.Added)
	}
	return 0
}

func count(notes int) string {
	if notes == 1 {
		return "1 note"
	}
	return fmt.Sprintf("%d notes", notes)
}

func when(t int64) string { return time.Unix(t, 0).Format("Jan 2, 2006 at 15:04") }

func status(u *ui, d dir) int {
	c, err := d.loadConfig()
	if err != nil {
		u.say("Not set up yet.")
		return 1
	}
	s := d.loadState()
	show := func(what, value string) { u.say("  %-18s %s", what, value) }
	u.say("Journey uploader %s", version)
	show("Page", c.Address)
	show("Player", c.Player)
	if c.Key != "" {
		show("Key", "set")
	}
	folder := c.Folder
	if folder == "" {
		if f := findFolders(); len(f) > 0 {
			folder = f[0]
		}
	}
	switch {
	case folder == "":
		show("Game folder", "not found yet")
	case !isDir(folder):
		show("Game folder", folder+" (not there any more)")
	default:
		show("Game folder", folder)
		addon := installedAddon(folder)
		if addon == "" {
			addon = "not installed"
		} else if newer(ourAddon(), addon) {
			addon += " (" + ourAddon() + " comes with this program: change the settings to update)"
		}
		show("Add-on", addon)
		show("Notes files", strconv.Itoa(len(noteFiles(folder))))
	}
	yesNo := map[bool]string{true: "yes", false: "no"}
	show("Starts by itself", yesNo[startupIsOn(d)])
	show("Running now", yesNo[d.running()])
	if s.Good > 0 {
		show("Last sent", fmt.Sprintf("%s (%s, %d new)", when(s.Good), count(s.Lines), s.Added))
	} else {
		show("Last sent", "never")
	}
	if s.Problem != "" {
		show("Problem", s.Problem+" Since "+when(s.Since)+".")
	}
	show("Its own files", string(d))
	return 0
}

func menu(u *ui, d dir) int {
	code := status(u, d)
	for {
		u.say("\n  1  Send now\n  2  Change the settings\n  3  Show how it's going\n  4  Remove it\n  5  Close")
		answer := u.ask("Type a number:", "5")
		u.say("")
		if u.gone {
			return code
		}
		switch answer {
		case "1":
			code = sendNow(u, d)
		case "2":
			code = setup(u, d)
		case "3":
			code = status(u, d)
		case "4":
			return uninstall(u, d)
		case "5":
			return code
		}
	}
}

func uninstall(u *ui, d dir) int {
	c, _ := d.loadConfig()
	if !u.yes("Remove the uploader and its settings? Your saved notes stay.", false) {
		u.say("Nothing was changed.")
		return 0
	}
	code := 0
	if err := startupOff(d); err != nil {
		u.say("Couldn't take it out of start-up: %v", err)
		code = 1
	} else {
		u.say("It no longer starts with the computer.")
	}
	if !d.stopRunning() {
		u.say("The copy that's running doesn't stop; it ends by itself soon.")
	}
	if c.Folder != "" && installedAddon(c.Folder) != "" {
		if u.yes("Remove the Fight Notes add-on from the game too?", false) {
			if err := removeAddon(c.Folder); err != nil {
				u.say("Couldn't remove the add-on: %v", err)
				code = 1
			} else {
				u.say("The add-on is gone. The notes it saved are still there.")
			}
		} else {
			u.say("The add-on stays.")
		}
	}
	for _, name := range []string{"settings.json", "sent.json", "log.txt", "log.old.txt", "stop", "running.lock"} {
		if err := os.Remove(d.path(name)); err != nil && !os.IsNotExist(err) {
			u.say("Couldn't remove %s: %v", d.path(name), err)
			code = 1
		}
	}
	gone := waitFor(5*time.Second, func() bool {
		if me, err := os.Executable(); err == nil && runtime.GOOS == "windows" && sameFile(me, d.program()) {
			return true // Windows doesn't let a program delete itself
		}
		err := os.Remove(d.program())
		return err == nil || os.IsNotExist(err)
	})
	os.Remove(string(d))
	if _, err := os.Stat(d.program()); err == nil || !gone {
		u.say("One file is left; you can delete it yourself: %s", d.program())
	}
	u.say("Removed.")
	return code
}
