package main

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Where Windows programs' folders (Wine "prefixes" or "bottles") usually are, below the home folder.
var prefixes = map[string][]string{
	"darwin": {
		"Library/Application Support/CrossOver/Bottles/*",
		"Library/Containers/com.isaacmarovitz.Whisky/Bottles/*",
		"Library/Application Support/com.isaacmarovitz.Whisky/Bottles/*",
		"Library/PlayOnMac/wineprefix/*",
		"Applications/*.app/Contents/SharedSupport/prefix",
		"Applications/*/*.app/Contents/SharedSupport/prefix",
		"Games/Heroic/Prefixes/*",
		"Games/Heroic/Prefixes/default/*",
		".wine",
		".local/share/wineprefixes/*",
	},
	"linux": {
		".local/share/bezgelor/prefix",
		".wine",
		".local/share/wineprefixes/*",
		"Games/*",
		"Games/*/pfx",
		"Games/*/prefix",
		"Games/umu/*",
		"Games/Heroic/Prefixes/*",
		"Games/Heroic/Prefixes/default/*",
		".local/share/lutris/prefixes/*",
		".local/share/bottles/bottles/*",
		".var/app/com.usebottles.bottles/data/bottles/bottles/*",
		".local/share/Steam/steamapps/compatdata/*/pfx",
		".steam/steam/steamapps/compatdata/*/pfx",
		".var/app/com.valvesoftware.Steam/.local/share/Steam/steamapps/compatdata/*/pfx",
		".PlayOnLinux/wineprefix/*",
		".cxoffice/*",
	},
}

const inPrefix = "drive_c/users/*/AppData/Roaming/[Nn][Cc][Ss][Oo][Ff][Tt]/[Ww]ild[Ss]tar"

func globSafe(s string) string {
	return strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(s)
}

func findFolders() []string {
	home, _ := os.UserHomeDir()
	return foldersFor(runtime.GOOS, home, os.Getenv("APPDATA"), os.Getenv("WINEPREFIX"))
}

// foldersFor lists the game's data folders, the one used last first.
func foldersFor(goos, home, appdata, wineprefix string) []string {
	var found []string
	if goos == "windows" {
		if appdata != "" {
			found = append(found, filepath.Join(appdata, "NCSOFT", "WildStar"))
		}
	} else {
		var bases []string
		if wineprefix != "" {
			bases = append(bases, globSafe(wineprefix))
		}
		if home != "" {
			for _, p := range prefixes[goos] {
				bases = append(bases, filepath.Join(globSafe(home), p))
			}
		}
		for _, b := range bases {
			m, _ := filepath.Glob(filepath.Join(b, inPrefix))
			found = append(found, m...)
		}
	}
	used := map[string]int64{}
	seen := map[string]bool{}
	var out []string
	for _, f := range found {
		i, err := os.Stat(f)
		if err != nil || !i.IsDir() {
			continue
		}
		real, err := filepath.EvalSymlinks(f)
		if err != nil {
			real = f
		}
		if seen[real] {
			continue // Wine's user folders can be links to each other
		}
		seen[real] = true
		used[f] = lastUsed(f)
		out = append(out, f)
	}
	sort.SliceStable(out, func(a, b int) bool { return used[out[a]] > used[out[b]] })
	return out
}

func lastUsed(folder string) int64 {
	last := int64(0)
	for _, f := range append(noteFiles(folder), folder, filepath.Join(folder, "AddonSaveData")) {
		if i, err := os.Stat(f); err == nil {
			last = max(last, i.ModTime().Unix())
		}
	}
	return last
}

// folderFrom makes sense of a folder someone typed, pasted or dragged in.
func folderFrom(s, goos, home string) (string, bool) {
	s = strings.TrimSpace(s)
	if len(s) > 1 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		s = s[1 : len(s)-1]
	}
	if s == "~" || strings.HasPrefix(s, "~/") {
		s = home + s[1:]
	}
	tries := []string{s}
	if goos != "windows" { // dragged into a terminal: "My\ Folder"
		var b strings.Builder
		for i := 0; i < len(s); i++ {
			if s[i] == '\\' && i+1 < len(s) {
				i++
			}
			b.WriteByte(s[i])
		}
		tries = append(tries, b.String())
	}
	for _, t := range tries {
		if t == "" || !filepath.IsAbs(t) {
			continue
		}
		t = filepath.Clean(t)
		switch strings.ToLower(filepath.Base(t)) {
		case "addons", "addonsavedata":
			t = filepath.Dir(t)
		}
		if strings.EqualFold(filepath.Base(t), "WildStar") && !isDir(filepath.Join(t, "Client64")) && isDir(t) {
			return t, true
		}
		var m []string
		for _, p := range []string{inPrefix, strings.TrimPrefix(inPrefix, "drive_c/"), "[Nn][Cc][Ss][Oo][Ff][Tt]/[Ww]ild[Ss]tar", "[Ww]ild[Ss]tar"} {
			got, _ := filepath.Glob(filepath.Join(globSafe(t), filepath.FromSlash(p)))
			m = append(m, got...)
		}
		for _, f := range m {
			if isDir(f) && !isDir(filepath.Join(f, "Client64")) {
				return f, true
			}
		}
	}
	return "", false
}

func isDir(p string) bool {
	i, err := os.Stat(p)
	return err == nil && i.IsDir()
}
