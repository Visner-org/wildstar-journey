package main

import (
	"embed"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The add-on. build.sh copies it here from ../addon/Journey.
//
//go:embed addon/Journey.lua addon/LICENSE.txt addon/toc.xml
var addonFiles embed.FS

var addonNames = []string{"Journey.lua", "LICENSE.txt", "toc.xml"} // toc.xml last: with it the add-on counts as there

func addonFolder(folder string) string { return filepath.Join(folder, "Addons", "Journey") }

// oldName is what the add-on was called before 0.4.0. Its saved notes are still read.
const oldName = "FightNotes"

// removeOld takes the add-on under its old name away, or both would note the same things.
func removeOld(folder string) error {
	return removeFiles(filepath.Join(folder, "Addons", oldName), oldName)
}

func removeFiles(dir, name string) error {
	for _, f := range []string{"toc.xml", name + ".lua", "LICENSE.txt"} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	os.Remove(dir) // only if nothing else is in it
	return nil
}

func tocVersion(b []byte) string {
	var toc struct {
		Version string `xml:"Version,attr"`
	}
	if xml.Unmarshal(b, &toc) != nil {
		return ""
	}
	return toc.Version
}

func ourAddon() string {
	b, _ := addonFiles.ReadFile("addon/toc.xml")
	return tocVersion(b)
}

func installedAddon(folder string) string {
	b, err := os.ReadFile(filepath.Join(addonFolder(folder), "toc.xml"))
	if err != nil {
		return ""
	}
	return tocVersion(b)
}

// newer: is version a after version b? 0.10.0 is after 0.9.1.
func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(x), len(y)); i++ {
		var n, m int
		if i < len(x) {
			n, _ = strconv.Atoi(strings.TrimSpace(x[i]))
		}
		if i < len(y) {
			m, _ = strconv.Atoi(strings.TrimSpace(y[i]))
		}
		if n != m {
			return n > m
		}
	}
	return false
}

// installAddon returns the version that was there before, and whether ours was put in.
func installAddon(folder string) (before string, wrote bool, err error) {
	defer func() {
		if err == nil {
			err = removeOld(folder)
		}
	}()
	to := addonFolder(folder)
	_, tocErr := os.Stat(filepath.Join(to, "toc.xml"))
	before = installedAddon(folder)
	if tocErr == nil && before == "" {
		return "", false, errors.New("there's a Journey add-on there already that this program doesn't understand, so it was left alone")
	}
	_, luaErr := os.Stat(filepath.Join(to, "Journey.lua"))
	if before != "" && luaErr == nil && !newer(ourAddon(), before) {
		return before, false, nil
	}
	if before != "" && newer(before, ourAddon()) {
		return before, false, nil
	}
	if err := os.MkdirAll(to, 0o755); err != nil {
		return before, false, err
	}
	for _, name := range addonNames {
		b, err := addonFiles.ReadFile("addon/" + name)
		if err == nil {
			err = replaceFile(filepath.Join(to, name), b, 0o644)
		}
		if err != nil {
			return before, false, err
		}
	}
	return before, true, nil
}

// removeAddon takes away only the add-on's own files, and its folder if nothing else is in it.
func removeAddon(folder string) error {
	if err := removeOld(folder); err != nil {
		return err
	}
	return removeFiles(addonFolder(folder), "Journey")
}
