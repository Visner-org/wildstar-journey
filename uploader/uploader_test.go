package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

type page struct {
	*httptest.Server
	mu     sync.Mutex
	status int
	body   string
	got    []string
	keys   []string
}

func newPage(t *testing.T) *page {
	p := &page{status: 200, body: `{"ok": true, "added": 1}`}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		p.mu.Lock()
		defer p.mu.Unlock()
		p.got = append(p.got, r.Method+" "+r.URL.Path+" "+string(b))
		p.keys = append(p.keys, r.Header.Get("X-Journey-Key"))
		if p.status == 302 {
			w.Header().Set("Location", "https://login.example/")
		}
		w.WriteHeader(p.status)
		io.WriteString(w, p.body)
	}))
	t.Cleanup(p.Close)
	return p
}

func (p *page) count() int { p.mu.Lock(); defer p.mu.Unlock(); return len(p.got) }
func (p *page) set(s int, b string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status, p.body = s, b
}

func xmlOf(lines ...string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><Document><N K="lines" T="t">`)
	for i, l := range lines {
		b.WriteString(fmt.Sprintf(`<N F="%d" T="s" V="`, i+1))
		xml.EscapeText(&b, []byte(l))
		b.WriteString(`"/>`)
	}
	return b.String() + `</N><N K="version" T="n" V="1"/></Document>`
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func eq(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %v\nwant %v", got, want)
	}
}

func TestOnce(t *testing.T) {
	p := newPage(t)
	d, game := dir(t.TempDir()), t.TempDir()
	if err := d.saveConfig(config{Address: p.URL, Player: "someone", Key: "abc", Folder: game}); err != nil {
		t.Fatal(err)
	}
	look := func(force bool) error { _, err := d.once(force); return err }
	eq(t, look(false), nil)
	eq(t, p.count(), 0) // no notes: nothing sent

	a := filepath.Join(game, "AddonSaveData", "one", "FightNotes_0_Acct.xml")
	b := filepath.Join(game, "AddonSaveData", "two", "FightNotes_0_Acct.xml")
	write(t, a, xmlOf("1798422858;zone;5998 Arkship; Bay & Co", "1798422810;shape;x", "1798422800;level;3",
		"1798422800;level;3", "junk"))
	write(t, b, xmlOf("1798422850;level;9"))
	p.set(500, "oops")
	if look(false) == nil || d.loadState().Problem == "" {
		t.Fatal("a page that's down is a problem to remember")
	}
	p.set(200, `{"ok": true, "added": 3}`)
	eq(t, look(false), nil)
	eq(t, p.got[1], `POST /api/notes {"lines":[[1798422800,"level","3"],[1798422850,"level","9"],[1798422858,"zone","5998 Arkship; Bay \u0026 Co"]],"player":"someone"}`)
	eq(t, p.keys[1], "abc")
	eq(t, d.loadState().Problem, "")
	eq(t, look(false), nil)
	eq(t, p.count(), 2) // unchanged: not sent again

	whole := xmlOf("1798422900;level;10")
	write(t, b, whole[:60]) // half-written: the other one still goes
	eq(t, look(false), nil)
	eq(t, p.count(), 3)
	write(t, b, whole)
	eq(t, look(false), nil)
	if p.count() != 4 || !strings.Contains(p.got[3], "1798422900") {
		t.Fatal("the finished file goes out", p.got)
	}
	write(t, a, "<Document><N")
	write(t, b, "")
	eq(t, look(false), errHalfWritten)
	eq(t, p.count(), 4)
	write(t, a, whole)
	eq(t, look(false), nil)
	eq(t, p.count(), 5)
	eq(t, look(true), nil) // asked for: sent anyway
	eq(t, p.count(), 6)

	d.saveConfig(config{Address: p.URL, Player: "other", Folder: game})
	eq(t, look(false), nil)
	eq(t, p.count(), 7) // another player: everything again
}

func TestOtherPlayersStayHere(t *testing.T) {
	foe := func(name, kind string) note {
		return note{1, "foe", name + " id 7 type " + kind + " rank 1 level 3 health 9"}
	}
	notes := []note{
		{1, "who", "Me Myself | Mordesh | Stalker | Realm | level 4"},
		foe("Rat by Night", "NonPlayer"), foe("Loud Person", "Player"),
		{2, "kill", "Rat by Night by Me Myself"},
		{3, "kill", "Rat by Night by Loud Person"},
		{4, "kill", "Rat by Night by Unseen Person"},
		{5, "kill", "Loud Person by Me Myself"},
		{6, "kill", "Unseen Person by Me Myself"},
		{7, "kill", "Me Myself by Loud Person"},
		{8, "kill", "Unseen Person"},
		{9, "death", "Loud Person"}, {9, "death", "Me Myself (me)"},
		{10, "foe-end", "Loud Person id 7 dead"}, {10, "shape", "Loud Person"},
	}
	got := useful(notes, ownNames(notes, nil))
	eq(t, got, []note{
		notes[0], notes[1], notes[3],
		{3, "kill", "Rat by Night by ?"}, {4, "kill", "Rat by Night by ?"},
		{7, "kill", "Me Myself by ?"}, {9, "death", "Me Myself (me)"},
	})
	b, _ := json.Marshal(got)
	if strings.Contains(string(b), "Person") {
		t.Fatal(string(b))
	}
}

func TestParse(t *testing.T) {
	n, err := parseNotes([]byte("\ufeff" + xmlOf("1798422800;zone;1 Caf\xe9 \"x\" <é>")))
	if err != nil || len(n) != 1 || n[0].Text != "1 Caf\ufffd \"x\" <é>" && n[0].Text != "1 Caf? \"x\" <é>" {
		t.Fatal(n, err)
	}
	whole := xmlOf("1798422800;level;3")
	for i := 0; i < len(whole); i++ {
		if _, err := parseNotes([]byte(whole[:i])); err == nil {
			t.Fatalf("cut at %d looked whole", i)
		}
	}
}

func TestBatches(t *testing.T) {
	eq(t, len(batches(nil)), 1)
	many := make([]note, 12001)
	for i := range many {
		many[i] = note{int64(i), "level", "1"}
	}
	total := 0
	for _, b := range batches(many) {
		total += len(b)
		if len(b) > maxLines {
			t.Fatal("too many")
		}
	}
	eq(t, total, len(many))
	long := make([]note, 3000)
	for i := range long {
		long[i] = note{1, "zone", strings.Repeat("x", 1000)}
	}
	for _, b := range batches(long) {
		if j, _ := json.Marshal(b); len(j) > maxBytes+10 {
			t.Fatal("too big", len(j))
		}
	}
}

func TestAddress(t *testing.T) {
	for in, want := range map[string]string{
		"journey.example.org":                    "https://journey.example.org",
		" https://Journey.Example.org/ ":         "https://journey.example.org",
		"http://10.0.0.5:5087/?player=x#a":       "http://10.0.0.5:5087",
		"https://example.org/j/api/notes":        "https://example.org/j",
		"ftp://example.org":                      "",
		"file:///etc/passwd":                     "",
		"":                                       "",
		"two words":                              "",
		"https://me:secret@example.org":          "",
		"javascript://example.org/%0aalert(1)//": "",
	} {
		got, err := cleanAddress(in)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for in, want := range map[string]bool{
		"https://example.org": false, "http://example.org": true, "http://8.8.8.8": true,
		"http://192.168.1.2:80": false, "http://100.70.1.2": false, "http://localhost:1": false,
		"http://[::1]:5": false, "http://box.tail1.ts.net": false, "http://nas": false, "http://nas.local": false,
	} {
		if openToOthers(in) != want {
			t.Error(in)
		}
	}
}

func TestPageAnswers(t *testing.T) {
	p := newPage(t)
	c := config{Address: p.URL, Player: "x"}
	for _, x := range []struct {
		status     int
		body, want string
	}{
		{400, `{"ok": false, "error": "unknown player"}`, "doesn't know that player"},
		{302, "", "leads somewhere else (https://login.example)"},
		{200, "<html>login</html>", "isn't a Journey page"},
		{200, `{"ok": false, "error": "no\u001b[2J way"}`, "no [2J way"},
		{403, "Forbidden", "didn't let us in"}, {404, "", "no Journey page"},
		{507, `{"ok": false, "error": "no room left"}`, "no room"}, {502, "bad", "error 502"},
	} {
		p.set(x.status, x.body)
		_, err := post(c, nil)
		if err == nil || !strings.Contains(err.Error(), x.want) {
			t.Errorf("%d %s: %v", x.status, x.body, err)
		}
	}
	p.Close()
	if _, err := post(c, nil); err == nil || !strings.Contains(err.Error(), "didn't answer") {
		t.Error(err)
	}
}

func TestBitByBit(t *testing.T) {
	pause = 0
	left := 1500
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := min(left, 600)
		left -= n
		if left > 0 {
			w.WriteHeader(503)
		}
		fmt.Fprintf(w, `{"ok": %t, "error": "a part", "more": %t, "added": %d}`, left == 0, left > 0, n)
	}))
	defer s.Close()
	c := config{Address: s.URL, Player: "x"}
	if n, err := post(c, nil); n != 1500 || err != nil {
		t.Error(n, err)
	}
	p := newPage(t)
	p.set(503, `{"ok": false, "more": true, "added": 0}`) // nothing taken: don't keep trying
	if _, err := post(config{Address: p.URL, Player: "x"}, nil); !errors.Is(err, errMore) {
		t.Error(err)
	}
}

func TestFolders(t *testing.T) {
	for _, x := range []struct{ goos, prefix string }{
		{"darwin", "Library/Application Support/CrossOver/Bottles/My Game"},
		{"darwin", "Library/Containers/com.isaacmarovitz.Whisky/Bottles/0A1B-22"},
		{"darwin", ".wine"},
		{"linux", ".local/share/bezgelor/prefix"},
		{"linux", ".local/share/Steam/steamapps/compatdata/123/pfx"},
	} {
		home := filepath.Join(t.TempDir(), "odd [home]")
		want := filepath.Join(home, x.prefix, "drive_c/users/someone/AppData/Roaming/NCSOFT/WildStar")
		os.MkdirAll(want, 0o755)
		os.Symlink("someone", filepath.Join(home, x.prefix, "drive_c/users/link"))
		got := foldersFor(x.goos, home, "", "")
		if len(got) != 1 || !sameFile(got[0], want) {
			t.Fatal(x, got)
		}
		escaped := strings.NewReplacer(" ", `\ `, "[", `\[`, "]", `\]`).Replace(want)
		for _, typed := range []string{want, `"` + want + `"`, want + "/", filepath.Join(want, "AddonSaveData"),
			filepath.Dir(want), filepath.Join(home, x.prefix), filepath.Join(home, x.prefix, "drive_c"), escaped + " ",
			"~/" + x.prefix} {
			f, ok := folderFrom(typed, x.goos, home)
			if !ok || !sameFile(f, want) {
				t.Error(typed, f, ok)
			}
		}
		for _, typed := range []string{"", "relative", home, "/nowhere"} {
			if f, ok := folderFrom(typed, x.goos, home); ok {
				t.Error(typed, f)
			}
		}
	}
	appdata := t.TempDir()
	eq(t, len(foldersFor("windows", "", appdata, "")), 0)
	os.MkdirAll(filepath.Join(appdata, "NCSOFT", "WildStar"), 0o755)
	eq(t, foldersFor("windows", "", appdata, ""), []string{filepath.Join(appdata, "NCSOFT", "WildStar")})

	home := t.TempDir() // the one played last comes first
	for i, b := range []string{"a", "b", "c"} {
		f := filepath.Join(home, "Games", b, "drive_c/users/u/AppData/Roaming/NCSOFT/WildStar")
		os.MkdirAll(f, 0o755)
		at := time.Unix(int64(1000+i*(5-2*i)), 0) // a 1000, b 1003, c 1002
		os.Chtimes(f, at, at)
	}
	got := foldersFor("linux", home, "", "")
	if len(got) != 3 || !strings.Contains(got[0], "/b/") {
		t.Fatal(got)
	}
}

func TestAddon(t *testing.T) {
	for _, name := range addonNames { // the copy inside is the real one
		a, _ := addonFiles.ReadFile("addon/" + name)
		if b, err := os.ReadFile("../addon/FightNotes/" + name); err == nil && !bytes.Equal(a, b) {
			t.Fatal("addon/ is old: run build.sh")
		}
	}
	if ourAddon() == "" || !newer("0.10.0", "0.9.1") || newer("1.0", "1.0.0") || newer("0.2.2", "0.2.10") {
		t.Fatal("versions")
	}
	game := t.TempDir()
	toc := filepath.Join(addonFolder(game), "toc.xml")
	put := func(v string) {
		write(t, toc, `<Addon Name="FightNotes" Version="`+v+`"/>`)
		write(t, filepath.Join(addonFolder(game), "FightNotes.lua"), "theirs")
	}
	check := func(v string, want bool) {
		t.Helper()
		_, wrote, err := installAddon(game)
		if err != nil || wrote != want || installedAddon(game) != v {
			t.Fatal(wrote, err, installedAddon(game))
		}
	}
	check(ourAddon(), true)
	check(ourAddon(), false)
	put("0.0.1")
	check(ourAddon(), true)
	put("99.0")
	check("99.0", false)
	os.Remove(filepath.Join(addonFolder(game), "FightNotes.lua"))
	check("99.0", false)
	write(t, toc, "who knows")
	if _, wrote, err := installAddon(game); err == nil || wrote {
		t.Fatal("an unknown one is left alone")
	}
	write(t, filepath.Join(addonFolder(game), "mine.txt"), "keep")
	if err := removeAddon(game); err != nil || !isDir(addonFolder(game)) {
		t.Fatal("someone else's file stays")
	}
}

func TestStartupFiles(t *testing.T) {
	exe := `/Users/a & b/Library/Application Support/<x>/journey-uploader`
	dec := xml.NewDecoder(strings.NewReader(launchAgent(exe)))
	var texts, keys []string
	in := ""
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		switch x := tok.(type) {
		case xml.StartElement:
			in = x.Name.Local
		case xml.EndElement:
			in = ""
		case xml.CharData:
			if in == "string" {
				texts = append(texts, string(x))
			} else if in == "key" {
				keys = append(keys, string(x))
			}
		}
	}
	eq(t, texts, []string{agentLabel, exe, "run"})
	eq(t, keys, []string{"Label", "ProgramArguments", "RunAtLoad", "KeepAlive", "SuccessfulExit", "ThrottleInterval"})
	if u := systemdUnit(`/home/a b/50%$x"/p`); !strings.Contains(u, `ExecStart="/home/a b/50%%$$x\"/p" run`) {
		t.Fatal(u)
	}
}

func TestRunLoop(t *testing.T) {
	p := newPage(t)
	p.set(503, "")
	d, game := dir(t.TempDir()), t.TempDir()
	write(t, filepath.Join(game, "AddonSaveData", "one", "FightNotes_0_Acct.xml"), xmlOf("1798422800;level;3"))
	d.saveConfig(config{Address: p.URL, Player: "x", Folder: game})
	done := make(chan int)
	go func() { done <- run(d, 100*time.Millisecond, nil) }()
	if !waitFor(5*time.Second, func() bool { return p.count() >= 3 }) {
		t.Fatal("it keeps trying")
	}
	eq(t, d.running(), true)
	eq(t, run(d, time.Second, nil), 0) // a second copy leaves at once
	p.set(200, `{"ok":true,"added":1}`)
	if !waitFor(5*time.Second, func() bool { return d.loadState().Good > 0 }) {
		t.Fatal("back up: sent")
	}
	n := p.count()
	time.Sleep(500 * time.Millisecond)
	eq(t, p.count(), n)
	eq(t, d.stopRunning(), true)
	eq(t, <-done, 0)
	log, _ := os.ReadFile(d.path("log.txt"))
	eq(t, strings.Count(string(log), "error 503"), 1)
}

func TestNobodyThere(t *testing.T) {
	d := dir(filepath.Join(t.TempDir(), "x"))
	var out bytes.Buffer
	eq(t, setup(newUI(strings.NewReader("nonsense://x\n"), &out), d), 1)
	if _, err := os.Stat(string(d)); err == nil {
		t.Fatal("something was saved", out.String())
	}
}
