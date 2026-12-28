package main

import (
	"errors"
	"fmt"
	"net/url"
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

// questions asks where the page is, its name and its password. Enter keeps what was there.
func questions(u *ui, c *config) error {
	def := "1"
	if c.Address != "" && !isHosted(c.Address) {
		def = "2"
	}
	u.say("Where is your page?")
	u.say("  1  On %s", siteName())
	u.say("  2  On your own server")
	for {
		where := u.ask("Type 1 or 2, or just press Enter for "+def+":", "")
		if u.gone {
			return errNoAnswer
		}
		if where == "" {
			where = def
		}
		u.say("")
		switch where {
		case "1":
			return hostedQuestions(u, c)
		case "2":
			return ownQuestions(u, c)
		}
		u.say("  Please type 1 or 2.")
	}
}

func pasteHint() string {
	switch runtime.GOOS {
	case "windows":
		return "To paste here, press Ctrl+V or click the right mouse button."
	case "darwin":
		return "To paste here, press Command+V."
	}
	return "To paste here, press Ctrl+Shift+V."
}

func hostedQuestions(u *ui, c *config) error {
	if !isHosted(c.Address) { // another place: that name and password are no use here
		*c = config{Folder: c.Folder}
	}
	c.Address = hosted
	if c.Player == "" {
		u.say("No page yet? Make one first, it's free: %s/new", hosted)
		u.say("Pick a name there and save the password you get. Then come back here.")
		u.say("%s", pasteHint())
		u.say("")
	}
	for {
		s := u.ask("Your page's name:", c.Player)
		if u.gone {
			return errNoAnswer
		}
		name, err := pageName(s)
		if s == "" {
			err = fmt.Errorf("a name is needed. No page yet? Make one at %s/new", hosted)
		}
		if err == errOtherSite {
			u.say("  That address isn't on %s.", siteName())
			if u.yes("  Is it your own server?", false) {
				u.say("")
				if a, err := cleanAddress(s); err == nil {
					*c = config{Address: a, Folder: c.Folder}
				}
				return ownQuestions(u, c)
			}
			if u.gone {
				return errNoAnswer
			}
			continue
		}
		if err != nil {
			u.say("  Sorry, %v.", err)
			continue
		}
		c.Player = name
		break
	}
	for {
		q := "Your page's password:"
		if c.Key != "" {
			q = "Your page's password (Enter keeps the one you have):"
		}
		k := strings.ToLower(strings.Trim(u.ask(q, ""), `"' `))
		switch {
		case u.gone:
			return errNoAnswer
		case k == "" && c.Key != "":
			return nil
		case k == "":
			u.say("  You got it when you made the page. The site can't show it again.")
			u.say("  Lost it? Then make a new page: %s/new", hosted)
		case !goodPassword.MatchString(k):
			u.say("  Sorry, that's not the whole password. It's \"journey-\" and then 32 letters")
			u.say("  and numbers. Copy it again, all of it.")
		default:
			c.Key = k
			return nil
		}
	}
}

func ownQuestions(u *ui, c *config) error {
	old := *c
	if isHosted(c.Address) {
		*c = config{Folder: c.Folder}
	}
	for {
		a, err := cleanAddress(u.ask("The page's address:", c.Address))
		if u.gone {
			return errNoAnswer
		}
		if err != nil {
			u.say("  Sorry, %v.", err)
			continue
		}
		if strings.HasSuffix(a, "://"+siteName()) || strings.Contains(a, "://"+siteName()+"/") {
			u.say("  That's on %s, so only its name and password are needed.", siteName())
			if isHosted(old.Address) {
				*c = old
			}
			if name, err := pageName(a); err == nil {
				*c = config{Address: hosted, Player: name, Folder: c.Folder}
			}
			return hostedQuestions(u, c)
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
		if !sameHost(a, c.Address) {
			c.Key = "" // it was for another server
		}
		c.Address = a
		break
	}
	for {
		q := "Your player name on the page:"
		if c.Player == "" {
			q = "Your player name on the page (\"me\" if you didn't change it):"
		}
		p := u.ask(q, c.Player)
		if u.gone {
			return errNoAnswer
		}
		if looksLikePassword(p) {
			u.say("  Sorry, that looks like your password. The name comes first.")
			continue
		}
		if p == "" || len(p) > 64 || !plain(p) {
			u.say("  Sorry, a name is needed (at most 64 letters).")
			continue
		}
		c.Player = p
		break
	}
	for {
		q := "Password, if you set one (Enter for none):"
		if c.Key != "" {
			q = "Password (Enter keeps the one you have, - removes it):"
		}
		k := u.ask(q, "")
		if u.gone {
			return errNoAnswer
		}
		if k == "-" {
			c.Key = ""
		} else if strings.ContainsFunc(k, func(r rune) bool { return r < 32 || r > 126 }) || len(k) > 500 {
			u.say("  Sorry, that can't be a password.")
			continue
		} else if k != "" {
			c.Key = k
		}
		return nil
	}
}

func sameHost(a, b string) bool {
	x, err1 := url.Parse(a)
	y, err2 := url.Parse(b)
	return err1 == nil && err2 == nil && x.Hostname() == y.Hostname()
}

// answers asks until the page says they're right, or can't say. False: stop, and keep the old settings.
func answers(u *ui, c *config) bool {
	for {
		if err := questions(u, c); err != nil {
			u.say("\nStopped: there was no answer. Nothing was changed.")
			return false
		}
		for {
			u.say("\nChecking...")
			err := check(*c)
			if err == nil {
				if c.Key != "" {
					u.say("OK: the name and password are right.")
				} else {
					u.say("OK: the page answered.")
				}
				return true
			}
			u.say("NOT YET: %s", err)
			var pe *pageError
			errors.As(err, &pe)
			if pe != nil && pe.answers {
				if u.yes("Change your answers?", pe.refused) {
					if pe.password {
						c.Key = ""
					}
					u.say("")
					break // ask again
				}
				if pe.refused && isHosted(c.Address) {
					u.say("Nothing was changed. Open this program again when you have the right ones.")
					return false
				}
			} else if u.yes("Try again now?", true) {
				continue
			}
			u.say("OK, it can try again later.")
			return true
		}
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
	u.say("JOURNEY UPLOADER SETUP")
	u.say("This sends your WildStar notes (levels, quests, places, fights) to your")
	u.say("Journey page. Answer a few questions and it does the rest.")
	u.say("")
	if !answers(u, &c) {
		return 1
	}

	u.say("")
	addonReady := false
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
	if err := d.saveConfig(c); err != nil {
		u.say("Couldn't save the settings: %v", err)
		return 1
	}
	u.say("Your settings are saved.")

	res, err := d.once(true)
	switch {
	case err != nil:
		u.say("NOT SENT YET: %s", err)
	case res.Lines > 0:
		u.say("IT WORKED: sent %s, %d of them new.", count(res.Lines), res.Added)
	default:
		u.say("IT WORKED. There are no notes to send yet: they come when you play.")
	}

	u.say("")
	code, byItself := 0, false
	if u.yes("Start it with the computer, so your notes are sent by themselves?", true) {
		if err := startWithComputer(d); err != nil {
			u.say("That didn't work: %v", err)
			code = 1
		} else if byItself = true; waitFor(8*time.Second, d.running) {
			u.say("Done. It's running now and looks for new notes every two minutes.")
			u.say("You can delete the file you downloaded; it keeps its own copy.")
		} else {
			u.say("Done. It starts the next time you log in to this computer.")
		}
	} else {
		d.stopRunning()
		if err := startupOff(d); err != nil {
			u.say("Couldn't take it out of start-up: %v", err)
		}
	}
	u.say("")
	next(u, c, addonReady, byItself)
	return code
}

// next says what the person does from here.
func next(u *ui, c config, addonReady, byItself bool) {
	u.say("WHAT HAPPENS NOW")
	if !addonReady {
		if c.Folder == "" {
			u.say("  1  Play WildStar once, then close it.")
		} else {
			u.say("  1  Close WildStar.")
		}
		u.say("  2  Open this program again and choose \"Change the settings\", so it can")
		u.say("     put the add-on in. Press Enter at every question to keep your answers.")
		return
	}
	u.say("  1  Play WildStar. Type /fn in the game's chat to see that the add-on is on.")
	u.say("  2  Log out when you're done: that's when the game saves your notes.")
	if byItself {
		u.say("  3  Your page updates by itself a few minutes later.")
	} else {
		u.say("  3  Open this program and choose \"Send now\".")
	}
	u.say("")
	u.say("Your page: %s", c.link())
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
	show("Page", c.link())
	if !isHosted(c.Address) {
		show("Player", c.Player)
	}
	if c.Key != "" {
		show("Password", "saved")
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
