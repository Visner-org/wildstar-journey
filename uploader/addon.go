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

// The add-on. build.sh copies it here from ../addon/FightNotes.
//
//go:embed addon/FightNotes.lua addon/toc.xml
var addonFiles embed.FS

var addonNames = []string{"FightNotes.lua", "toc.xml"} // toc.xml last: with it the add-on counts as there

func addonFolder(folder string) string { return filepath.Join(folder, "Addons", "FightNotes") }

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
	to := addonFolder(folder)
	_, tocErr := os.Stat(filepath.Join(to, "toc.xml"))
	before = installedAddon(folder)
	if tocErr == nil && before == "" {
		return "", false, errors.New("there's a FightNotes add-on there already that this program doesn't understand, so it was left alone")
	}
	_, luaErr := os.Stat(filepath.Join(to, "FightNotes.lua"))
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
	to := addonFolder(folder)
	for _, name := range []string{"toc.xml", "FightNotes.lua"} {
		if err := os.Remove(filepath.Join(to, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	os.Remove(to)
	return nil
}
