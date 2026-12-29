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

	a := filepath.Join(game, "AddonSaveData", "one", "Journey_0_Acct.xml")
	b := filepath.Join(game, "AddonSaveData", "two", "Journey_0_Acct.xml")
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
		goodKey:                                  "",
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
	c := config{Address: p.URL, Player: "x", Key: "0123456789abcdef"}
	for _, x := range []struct {
		status     int
		body, want string
	}{
		{400, `{"ok": false, "error": "unknown player"}`, "doesn't know that player"},
		{302, "", "leads somewhere else (https://login.example)"},
		{200, "<html>login</html>", "isn't a Journey page"},
		{200, `{"ok": false, "error": "no\u001b[2J way"}`, "no [2J way"},
		{403, `{"ok": false, "error": "wrong key"}`, "Check the password"},
		{500, `{"ok": false, "error": "what is 0123456789abcdef"}`, "what is ... (500)"},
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
		if b, err := os.ReadFile("../addon/Journey/" + name); err == nil && !bytes.Equal(a, b) {
			t.Fatal("addon/ is old: run build.sh")
		}
	}
	if ourAddon() == "" || !newer("0.10.0", "0.9.1") || newer("1.0", "1.0.0") || newer("0.2.2", "0.2.10") {
		t.Fatal("versions")
	}
	game := t.TempDir()
	toc := filepath.Join(addonFolder(game), "toc.xml")
	put := func(v string) {
		write(t, toc, `<Addon Name="Journey" Version="`+v+`"/>`)
		write(t, filepath.Join(addonFolder(game), "Journey.lua"), "theirs")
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
	os.Remove(filepath.Join(addonFolder(game), "Journey.lua"))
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
	write(t, filepath.Join(game, "AddonSaveData", "one", "Journey_0_Acct.xml"), xmlOf("1798422800;level;3"))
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

const goodKey = "journey-abcdefghijkmnpqrstuvwxyz23456789"

// site answers like journeys.visner.org: one page "testa" with goodKey, and one "other".
type site struct {
	*httptest.Server
	mu    sync.Mutex
	no    int // when set: every upload gets this
	error string
	posts []string
}

func newSite(t *testing.T) *site {
	s := &site{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		say := func(code int, why string) {
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(map[string]any{"ok": code == 200, "error": why})
		}
		if r.Method == "GET" {
			if name := strings.TrimPrefix(r.URL.Path, "/api/page/"); name == "testa" || name == "other" {
				say(200, "")
			} else {
				say(404, "no page with that name")
			}
			return
		}
		var data struct {
			Player string
			Lines  []any
		}
		json.NewDecoder(r.Body).Decode(&data)
		s.posts = append(s.posts, fmt.Sprintf("%s %s %d", r.URL.Path, data.Player, len(data.Lines)))
		switch {
		case s.no == -1:
			w.WriteHeader(403)
			io.WriteString(w, "<html>blocked</html>")
		case s.no != 0:
			say(s.no, s.error)
		case r.Header.Get("X-Journey-Key") != goodKey:
			say(403, "wrong password")
		case data.Player != "testa":
			say(400, "unknown player for this key")
		default:
			fmt.Fprintf(w, `{"ok": true, "added": %d}`, len(data.Lines))
		}
	}))
	t.Cleanup(s.Close)
	was := hosted
	hosted = s.URL
	t.Cleanup(func() { hosted = was })
	return s
}

func (s *site) answer(code int, why string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.no, s.error = code, why
}

func has(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Fatalf("no %q in:\n%s", p, text)
		}
	}
}

func typed(c *config, lines ...string) (bool, string) {
	var out bytes.Buffer
	ok := answers(newUI(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out), c)
	return ok, out.String()
}

func TestPageName(t *testing.T) {
	for in, want := range map[string]string{
		"testa": "testa", " Testa-2 ": "testa-2", "https://journeys.visner.org/testa": "testa",
		"journeys.visner.org/Testa/": "testa", "http://journeys.visner.org/testa?x=1#top": "testa", "/testa": "testa",
		"<https://journeys.visner.org/testa>": "testa",
		"":                                    "", "ab": "", "two words": "", "a--b": "", strings.Repeat("a", 25): "",
		"https://journeys.visner.org": "", "https://journeys.visner.org/new": "", "https://journeys.visner.org/a/b": "",
		"https://example.org/testa": "", "journey.visner.org": "", goodKey: "", "https://journeys.visner.org/" + goodKey: "",
	} {
		got, err := pageName(in)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%q: %q %v", in, got, err)
		}
		if err != nil && strings.Contains(err.Error(), goodKey) {
			t.Error("shows the password")
		}
	}
}

func TestHostedQuestions(t *testing.T) {
	newSite(t)
	wrong := "journey-" + strings.Repeat("z", 32)

	var c config
	ok, out := typed(&c, "", "", goodKey, hosted+"/Testa", "", "journey-short", " "+strings.ToUpper(goodKey)+" ")
	eq(t, ok, true)
	eq(t, c, config{Address: hosted, Player: "testa", Key: goodKey})
	has(t, out, "Make one first, it's free: "+hosted+"/new", "looks like your password", "can't show it again", "not the whole password", "name and password are right")

	c = config{}
	_, out = typed(&c, "", "testa", wrong, "", "", "", goodKey) // the wrong one isn't offered again
	eq(t, c.Key, goodKey)
	has(t, out, "The password isn't right. The page \"testa\" is there")
	c = config{}
	ok, out = typed(&c, "1", "nobody", wrong, "n")
	eq(t, ok, false)
	has(t, out, `There's no page called "nobody", and no page with that password.`, "Nothing was changed")
	c = config{}
	_, out = typed(&c, "1", "nobody", goodKey, "y", "", "testa", "")
	has(t, out, `There's no page called "nobody". The password is right`, "are right.")
	c = config{}
	_, out = typed(&c, "1", "other", goodKey, "n")
	has(t, out, `The password is for another page, not for "other".`)

	// To another server and back: the password doesn't go along.
	p := newPage(t)
	c = config{Address: hosted, Player: "testa", Key: goodKey, Folder: "/f"}
	ok, _ = typed(&c, "2", strings.Replace(p.URL, "127.0.0.1", "localhost", 1), "me", "")
	eq(t, ok, true)
	eq(t, p.keys, []string{""})
	c.Key = "theirs"
	_, out = typed(&c, "", p.URL, "", "")
	eq(t, p.keys[1], "")
	eq(t, c.Folder, "/f")
	// The site's address typed as your own server.
	c = config{}
	ok, out = typed(&c, "2", hosted+"/testa", "", goodKey)
	eq(t, ok, true)
	eq(t, c.Player, "testa")
	has(t, out, "only its name and password are needed")
	// Another address typed as the page's name.
	c = config{}
	ok, _ = typed(&c, "1", "http://localhost:1/x", "y", p.URL, "me", "k")
	eq(t, ok, true)
	eq(t, c, config{Address: p.URL, Player: "me", Key: "k"})
}

func TestHostedAnswers(t *testing.T) {
	s := newSite(t)
	c := config{Address: hosted, Player: "testa", Key: goodKey}
	for _, x := range []struct {
		code    int
		said    string
		want    string
		answers bool
	}{
		{403, "this page was taken down", "taken down", true},
		{429, "too many uploads this hour, the rest comes later", "limit for this hour", false},
		{429, "enough for today, the rest comes tomorrow", "limit for today", false},
		{429, "too many at once, wait a minute", "busy", false},
		{503, "busy, it's tried again by itself", "busy", false},
		{507, "no room left", "Your page is full", false},
		{415, "send it unpacked", "said no: send it unpacked", false},
		{-1, "", "doesn't know (403)", false}, // not the site itself: don't blame the password
	} {
		s.answer(x.code, x.said)
		var pe *pageError
		if err := check(c); !errors.As(err, &pe) || !strings.Contains(pe.text, x.want) || pe.answers != x.answers {
			t.Errorf("%d %s: %v", x.code, x.said, err)
		}
	}
	s.answer(0, "")
	s.Close()
	ok, out := typed(&c, "", "", "", "", "n") // tries once more, then goes on
	eq(t, ok, true)
	eq(t, strings.Count(out, "Check your internet"), 2)
}

// Settings written by 0.1.0, which had the site's address, or the page's own, typed in.
func TestOldSettings(t *testing.T) {
	s := newSite(t)
	d, game := dir(t.TempDir()), t.TempDir()
	write(t, filepath.Join(game, "AddonSaveData", "one", "Journey_0_Acct.xml"), xmlOf("1798422800;level;3"))
	for _, address := range []string{hosted, hosted + "/testa"} {
		write(t, d.path("settings.json"), fmt.Sprintf(`{"address": %q, "player": "testa", "key": %q, "folder": %q}`, address, goodKey, game))
		before, _ := os.ReadFile(d.path("settings.json"))
		if _, err := d.once(true); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		status(newUI(strings.NewReader(""), &out), d)
		has(t, out.String(), hosted+"/testa\n", "Password           saved")
		if strings.Contains(out.String(), goodKey) {
			t.Fatal("shows the password")
		}
		after, _ := os.ReadFile(d.path("settings.json"))
		eq(t, string(after), string(before))
		c, _ := d.loadConfig()
		ok, _ := typed(&c, "", "", "") // Enter keeps everything
		eq(t, ok, true)
		eq(t, c, config{Address: hosted, Player: "testa", Key: goodKey, Folder: game})
	}
	eq(t, s.posts, []string{"/api/notes testa 1", "/api/notes testa 0", "/testa/api/notes testa 1", "/api/notes testa 0"})
}

func TestPasswordStaysSecret(t *testing.T) {
	s := newSite(t)
	d, game := dir(t.TempDir()), t.TempDir()
	write(t, filepath.Join(game, "AddonSaveData", "one", "Journey_0_Acct.xml"), xmlOf("1798422800;level;3"))
	d.saveConfig(config{Address: hosted, Player: "testa", Key: goodKey, Folder: game})
	s.answer(418, "you sent "+goodKey)
	var out bytes.Buffer
	sendNow(newUI(strings.NewReader(""), &out), d)
	status(newUI(strings.NewReader(""), &out), d)
	done := make(chan int)
	go func() { done <- run(d, 100*time.Millisecond, nil) }()
	waitFor(5*time.Second, func() bool { b, _ := os.ReadFile(d.path("log.txt")); return strings.Contains(string(b), "418") })
	d.stopRunning()
	<-done
	log, _ := os.ReadFile(d.path("log.txt"))
	sent, _ := os.ReadFile(d.path("sent.json"))
	has(t, string(log), "418")
	if strings.Contains(out.String()+string(log)+string(sent), goodKey) {
		t.Fatal(out.String(), string(log), string(sent))
	}
}

func TestNext(t *testing.T) {
	say := func(c config, ready, byItself bool) string {
		var out bytes.Buffer
		next(newUI(strings.NewReader(""), &out), c, ready, byItself)
		return out.String()
	}
	c := config{Address: hosted, Player: "Testa", Folder: "/x"}
	has(t, say(c, true, true), "Log out", "by itself", hosted+"/testa")
	has(t, say(c, true, false), "Send now")
	has(t, say(config{Address: "https://x.example", Player: "me"}, false, true), "Play WildStar once", "Change the settings")
}

func TestOldName(t *testing.T) {
	game := t.TempDir()
	old := filepath.Join(game, "Addons", "FightNotes")
	write(t, filepath.Join(old, "toc.xml"), `<Addon Name="FightNotes" Version="0.3.2"/>`)
	write(t, filepath.Join(old, "FightNotes.lua"), "x")
	saved := filepath.Join(game, "AddonSaveData", "one", "FightNotes_0_Acct.xml")
	write(t, saved, "<Document/>")
	if _, wrote, err := installAddon(game); err != nil || !wrote {
		t.Fatal(wrote, err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Error("the old add-on is still there")
	}
	if got := noteFiles(game); len(got) != 1 || got[0] != saved {
		t.Error("the old notes aren't read:", got)
	}
}
