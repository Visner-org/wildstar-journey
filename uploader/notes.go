package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type note struct {
	Time       int64
	Kind, Text string
}

func (n note) MarshalJSON() ([]byte, error) { return json.Marshal([]any{n.Time, n.Kind, n.Text}) }

var lineForm = regexp.MustCompile(`(?s)^(\d{9,11});([\w-]+);(.*)$`)

func parseLine(s string) (note, bool) {
	m := lineForm.FindStringSubmatch(s)
	if m == nil {
		return note{}, false
	}
	t, err := strconv.ParseInt(m[1], 10, 64)
	return note{t, m[2], strings.TrimSpace(m[3])}, err == nil
}

// parseNotes reads one saved file. An error means it isn't whole (the game may be writing it).
func parseNotes(b []byte) ([]note, error) {
	b = bytes.TrimPrefix(bytes.ToValidUTF8(b, []byte("?")), []byte("\ufeff"))
	dec := xml.NewDecoder(bytes.NewReader(b))
	dec.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	var out []note
	some := false
	for {
		tok, err := dec.Token()
		if err == io.EOF && some {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		some = true
		if el.Name.Local != "N" {
			continue
		}
		for _, a := range el.Attr {
			if a.Name.Local == "V" {
				if n, ok := parseLine(a.Value); ok {
					out = append(out, n)
				}
			}
		}
	}
}

var foeForm = regexp.MustCompile(`^(.+?) id \S+ type (.+?) rank `)

// ownNames: my characters, from "Name | Race | ..." and "Name (me)".
func ownNames(notes []note, known []string) []string {
	names := slices.Clone(known)
	for _, n := range notes {
		name, ok := "", false
		switch n.Kind {
		case "who":
			name, _, ok = strings.Cut(n.Text, "|")
		case "death":
			name, ok = strings.CutSuffix(n.Text, "(me)")
		}
		if name = strings.TrimSpace(name); ok && name != "" && name != "?" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// useful: the lines the page gets, oldest first, each once, and no other player's name in any of them.
func useful(notes []note, names []string) []note {
	creatures, players := map[string]bool{}, map[string]bool{}
	for _, n := range notes {
		if n.Kind == "foe" {
			if m := foeForm.FindStringSubmatch(n.Text); m != nil {
				if m[2] == "Player" {
					players[m[1]] = true
				} else {
					creatures[m[1]] = true
				}
			}
		}
	}
	seen := map[note]bool{}
	out := []note{}
	for _, n := range notes {
		switch n.Kind {
		case "shape", "foe-end": // only for working on the add-on
			continue
		case "foe":
			if strings.Contains(n.Text, " type Player ") {
				continue
			}
		case "death":
			if !strings.HasSuffix(n.Text, "(me)") {
				continue
			}
		case "kill":
			// "victim by killer". The victim has to be a creature we met, or me. A killer who
			// isn't me may be another player, so the page gets "?", which it understands.
			i := strings.LastIndex(n.Text, " by ")
			if i < 0 {
				continue
			}
			victim, killer := n.Text[:i], n.Text[i+4:]
			mine := slices.Contains(names, victim)
			if !mine && (players[victim] || !creatures[victim]) {
				continue
			}
			if !slices.Contains(names, killer) {
				n.Text = victim + " by ?"
			}
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Time < out[b].Time })
	return out
}

// fingerprint: if none of this changed, there's nothing to send.
type fingerprint struct {
	Address string              `json:"address"`
	Player  string              `json:"player"`
	Files   map[string][2]int64 `json:"files"` // changed at, size
}

func (a *fingerprint) same(b *fingerprint) bool {
	if a == nil || b == nil || a.Address != b.Address || a.Player != b.Player || len(a.Files) != len(b.Files) {
		return false
	}
	for f, v := range a.Files {
		if w, ok := b.Files[f]; !ok || v != w {
			return false
		}
	}
	return true
}

func noteFiles(folder string) []string {
	base := filepath.Join(folder, "AddonSaveData")
	accounts, _ := os.ReadDir(base)
	var out []string
	for _, a := range accounts {
		for _, name := range []string{"Journey", oldName} {
			f := filepath.Join(base, a.Name(), name+"_0_Acct.xml")
			if i, err := os.Stat(f); err == nil && i.Mode().IsRegular() {
				out = append(out, f)
			}
		}
	}
	return out
}

var errHalfWritten = errors.New("The game is still saving its notes.")

// readFiles looks at each file's time and size before reading it, so a later change is always noticed.
// One unreadable file doesn't hold back the others.
func readFiles(files []string) (notes []note, seen map[string][2]int64, err error) {
	seen = map[string][2]int64{}
	whole := 0
	for _, f := range files {
		i, err := os.Stat(f)
		if err != nil {
			return nil, nil, err
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, err
		}
		seen[f] = [2]int64{i.ModTime().UnixNano(), i.Size()}
		if got, err := parseNotes(b); err == nil {
			notes = append(notes, got...)
			whole++
		}
	}
	if len(files) > 0 && whole == 0 {
		return nil, nil, errHalfWritten
	}
	return notes, seen, nil
}
