package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	maxLines = 5000       // in one post; the page takes 10,000
	maxBytes = 900 * 1024 // and 1.5 MB
	maxTries = 30         // of one post, when the page takes it bit by bit
)

var (
	errMore = errors.New("The page took a part of the notes. The rest follows by itself.")
	pause   = time.Second
)

// cleanAddress takes what a person pastes and returns the page's plain address.
func cleanAddress(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("the address is needed")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || strings.ContainsAny(u.Host, " \t") {
		return "", errors.New("that doesn't look like a web address")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("the address has to start with https:// or http://")
	}
	if u.User != nil {
		return "", errors.New("the address can't have a name or password in it")
	}
	if looksLikePassword(s) {
		return "", errors.New("that looks like your password. The address comes first")
	}
	path := strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/api/notes")
	return u.Scheme + "://" + strings.ToLower(u.Host) + strings.TrimRight(path, "/"), nil
}

// openToOthers: plain http to an address that isn't on this computer, a home network or a private VPN.
func openToOthers(address string) bool {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		return !(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
			netip.MustParsePrefix("100.64.0.0/10").Contains(ip))
	}
	if !strings.Contains(host, ".") {
		return false
	}
	for _, end := range []string{".local", ".lan", ".internal", ".localhost", ".home.arpa", ".ts.net"} {
		if strings.HasSuffix(host, end) {
			return false
		}
	}
	return true
}

// pageError is something the page said, or didn't, in plain words.
type pageError struct {
	text     string
	answers  bool // changing the answers given at setup may help
	refused  bool // the page is there, and says these answers are wrong
	password bool // it's the password that's wrong
}

func (e *pageError) Error() string { return e.text }

var client = &http.Client{
	Timeout: 60 * time.Second,
	// Never follow the page somewhere else with the notes.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func batches(notes []note) [][]note {
	var out [][]note
	from, size := 0, 0
	for i, n := range notes {
		b, _ := json.Marshal(n)
		if i > from && (i-from >= maxLines || size+len(b) > maxBytes) {
			out = append(out, notes[from:i])
			from, size = i, 0
		}
		size += len(b) + 1
	}
	return append(out, notes[from:]) // with no notes: one empty post, to see if the page is there
}

func post(c config, notes []note) (added int, err error) {
	for _, part := range batches(notes) {
		for try := 1; ; try++ {
			n, err := postOne(c, part)
			added += n
			if err == nil {
				break
			}
			// A busy page may take only some of them at a time: it keeps those, and the same part again brings the rest.
			if !errors.Is(err, errMore) || n == 0 || try == maxTries {
				return added, err
			}
			time.Sleep(pause)
		}
	}
	return added, nil
}

func postOne(c config, notes []note) (int, error) {
	if notes == nil {
		notes = []note{}
	}
	body, err := json.Marshal(map[string]any{"player": c.Player, "lines": notes})
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequest("POST", c.Address+"/api/notes", bytes.NewReader(body))
	if err != nil {
		return 0, &pageError{text: "The page's address isn't right.", answers: true}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "journey-uploader/"+version)
	if c.Key != "" {
		req.Header.Set("X-Journey-Key", c.Key)
	}
	r, err := client.Do(req)
	if err != nil {
		return 0, noAnswer(c, err)
	}
	defer r.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		return 0, noAnswer(c, err)
	}
	var answer struct {
		OK    bool   `json:"ok"`
		Added int    `json:"added"`
		More  bool   `json:"more"`
		Error string `json:"error"`
	}
	bad := json.Unmarshal(raw, &answer) != nil
	if r.StatusCode == 200 && !bad && answer.OK {
		return answer.Added, nil
	}
	if r.StatusCode == 503 && !bad && answer.More {
		return answer.Added, errMore
	}
	said := answer.Error
	if c.Key != "" { // a page could say it back; it's never shown or written down
		said = strings.ReplaceAll(said, c.Key, "...")
	}
	return 0, refusal(c, r, said)
}

func noAnswer(c config, err error) error {
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	if isHosted(c.Address) {
		text := "Couldn't reach " + siteName() + ". Check your internet."
		if errors.As(err, &cert) {
			text = "The connection to " + siteName() + " isn't safe, so nothing was sent. Check this computer's date and time."
		} else if errors.Is(err, context.DeadlineExceeded) {
			text = siteName() + " took too long to answer. Check your internet, or wait a few minutes."
		}
		return &pageError{text: text}
	}
	switch {
	case errors.As(err, &dns) && !dns.IsTimeout:
		return &pageError{text: "Couldn't find that address. Check the spelling and your internet. If the page is private, turn on the VPN you use for it.", answers: true}
	case errors.As(err, &cert):
		return &pageError{text: "The page's security certificate isn't right, so nothing was sent. Check the address.", answers: true}
	case strings.Contains(err.Error(), "server gave HTTP response to HTTPS client"):
		return &pageError{text: "The page only answers to http://, not https://. Check the address.", answers: true}
	case errors.Is(err, context.DeadlineExceeded):
		return &pageError{text: "The page took too long to answer. It may be down, or need a VPN.", answers: true}
	}
	return &pageError{text: "The page didn't answer. It may be down, or need a VPN.", answers: true}
}

func refusal(c config, r *http.Response, said string) error {
	said = oneLine(said)
	if isHosted(c.Address) {
		return hostedRefusal(c, r.StatusCode, said)
	}
	switch code := r.StatusCode; {
	case code >= 300 && code < 400:
		where := ""
		if u, err := r.Location(); err == nil {
			where = " (" + u.Scheme + "://" + u.Host + ")"
		}
		return &pageError{text: "The address leads somewhere else" + where + ", so nothing was sent. It may want a login first, or have a new address.", answers: true}
	case code == 400 && strings.Contains(said, "unknown player"):
		return &pageError{text: "The page doesn't know that player name. Check the spelling with whoever runs the page.", answers: true, refused: true}
	case code == 401 || code == 403:
		return &pageError{text: "The page didn't let us in. Check the password, or ask whoever runs the page if you need one or a VPN.", answers: true, refused: true, password: true}
	case code == 404 || code == 405:
		return &pageError{text: "There's no Journey page at that address.", answers: true}
	case code == 200 && said == "":
		return &pageError{text: "Something answered, but it isn't a Journey page. Check the address.", answers: true}
	case code == 507:
		return &pageError{text: "The page has no room left. Tell whoever runs it."}
	case said != "":
		return &pageError{text: fmt.Sprintf("The page said no: %s (%d).", said, code)}
	default:
		return &pageError{text: fmt.Sprintf("The page has a problem right now (error %d).", code)}
	}
}

// oneLine keeps a stranger's text from playing tricks on the screen.
func oneLine(s string) string {
	r := []rune(strings.Map(func(r rune) rune {
		if r < 32 || r >= 127 && r < 160 {
			return ' '
		}
		return r
	}, s))
	if len(r) > 200 {
		r = r[:200]
	}
	return strings.TrimSpace(string(r))
}

type result struct {
	Posted       bool
	Files        int
	Lines, Added int
}

// once does one look: read the notes and send them if they changed (or if forced).
func (d dir) once(force bool) (result, error) {
	c, err := d.loadConfig()
	if err != nil {
		return result{}, err
	}
	s := d.loadState()
	res, err := d.look(c, &s, force)
	if err != nil {
		if s.Problem != err.Error() {
			s.Problem, s.Since = err.Error(), time.Now().Unix()
			d.saveState(s)
		}
		return res, err
	}
	if res.Posted {
		s.Good, s.Lines, s.Added = time.Now().Unix(), res.Lines, res.Added
	}
	if res.Posted || s.Problem != "" {
		s.Problem, s.Since = "", 0
		if err := d.saveState(s); err != nil {
			return res, fmt.Errorf("couldn't write down what was sent: %w", err)
		}
	}
	return res, nil
}

func (d dir) look(c config, s *state, force bool) (result, error) {
	folder := c.Folder
	if folder == "" {
		if found := findFolders(); len(found) > 0 {
			folder = found[0]
		}
	} else if _, err := os.Stat(folder); err != nil && force {
		return result{}, fmt.Errorf("The game's folder isn't there any more: %s.", folder)
	}
	var files []string
	if folder != "" {
		files = noteFiles(folder)
	}
	res := result{Files: len(files)}
	if !force {
		now := &fingerprint{c.Address, c.Player, map[string][2]int64{}}
		for _, f := range files {
			if i, err := os.Stat(f); err == nil {
				now.Files[f] = [2]int64{i.ModTime().UnixNano(), i.Size()}
			}
		}
		if len(files) == 0 || now.same(s.Sent) {
			return res, nil
		}
	}
	notes, seen, err := readFiles(files)
	if errors.Is(err, errHalfWritten) {
		return res, err
	} else if err != nil {
		return res, fmt.Errorf("Couldn't read the notes: %w.", err)
	}
	s.Names = ownNames(notes, s.Names)
	send := useful(notes, s.Names)
	added, err := post(c, send)
	if err != nil {
		return res, err
	}
	s.Sent = &fingerprint{c.Address, c.Player, seen}
	res.Posted, res.Lines, res.Added = true, len(send), added
	return res, nil
}
