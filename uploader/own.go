package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// dir is the uploader's own folder: settings, what was sent, a short log and its own copy of the program.
type dir string

type config struct {
	Address string `json:"address"`
	Player  string `json:"player"`
	Key     string `json:"key,omitempty"`
	Folder  string `json:"folder,omitempty"` // the game's WildStar folder; empty: look for it each time
}

type state struct {
	Sent    *fingerprint `json:"sent,omitempty"`  // what the notes looked like at the last good send
	Names   []string     `json:"names,omitempty"` // my own characters
	Good    int64        `json:"last_good_send,omitempty"`
	Lines   int          `json:"lines,omitempty"`
	Added   int          `json:"added,omitempty"`
	Problem string       `json:"problem,omitempty"`
	Since   int64        `json:"problem_since,omitempty"`
}

func ownDir() (dir, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return dir(filepath.Join(base, "journey-uploader")), nil
}

func (d dir) path(name string) string { return filepath.Join(string(d), name) }

func (d dir) program() string {
	if runtime.GOOS == "windows" {
		return d.path("journey-uploader.exe")
	}
	return d.path("journey-uploader")
}

func (d dir) loadConfig() (config, error) {
	var c config
	err := readJSON(d.path("settings.json"), &c)
	if err == nil && (c.Address == "" || c.Player == "") {
		err = fmt.Errorf("the settings aren't complete")
	}
	return c, err
}

func (d dir) saveConfig(c config) error { return d.writeJSON("settings.json", c) }

func (d dir) loadState() state {
	var s state
	if readJSON(d.path("sent.json"), &s) != nil {
		return state{}
	}
	return s
}

func (d dir) saveState(s state) error { return d.writeJSON("sent.json", s) }

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (d dir) writeJSON(name string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(string(d), 0o700); err != nil {
		return err
	}
	return replaceFile(d.path(name), append(b, '\n'), 0o600)
}

// replaceFile never leaves half a file behind.
func replaceFile(path string, b []byte, mode os.FileMode) error {
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	if err := os.WriteFile(tmp, b, mode); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

const maxLog = 200 * 1024

func (d dir) log(text string) {
	path := d.path("log.txt")
	if i, err := os.Stat(path); err == nil && i.Size() > maxLog {
		os.Remove(d.path("log.old.txt"))
		os.Rename(path, d.path("log.old.txt"))
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), text)
}

// tryLock is held by the one copy that keeps running; the system lets go of it when that copy ends.
func (d dir) tryLock() (release func(), ok bool) {
	if os.MkdirAll(string(d), 0o700) != nil {
		return nil, false
	}
	return lockFile(d.path("running.lock"))
}

func (d dir) running() bool {
	if _, err := os.Stat(d.path("running.lock")); err != nil {
		return false
	}
	release, ok := d.tryLock()
	if ok {
		release()
	}
	return !ok
}

func waitFor(limit time.Duration, done func() bool) bool {
	for end := time.Now().Add(limit); ; time.Sleep(200 * time.Millisecond) {
		if done() {
			return true
		}
		if time.Now().After(end) {
			return false
		}
	}
}

// stopRunning asks the copy in the background to end, and waits for it.
func (d dir) stopRunning() bool {
	defer os.Remove(d.path("stop"))
	return waitFor(15*time.Second, func() bool {
		if !d.running() {
			return true
		}
		os.WriteFile(d.path("stop"), nil, 0o600)
		return false
	})
}

// installProgram puts a copy of this program in its own folder, so the download can be thrown away.
func (d dir) installProgram() (string, error) {
	me, err := os.Executable()
	if err != nil {
		return "", err
	}
	if sameFile(me, d.program()) {
		return d.program(), nil
	}
	b, err := os.ReadFile(me)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(string(d), 0o700); err != nil {
		return "", err
	}
	return d.program(), replaceFile(d.program(), b, 0o755)
}

func sameFile(a, b string) bool {
	x, err1 := os.Stat(a)
	y, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(x, y)
}
