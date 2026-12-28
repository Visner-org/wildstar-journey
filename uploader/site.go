package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
)

// The site that keeps pages for people. A page there is <hosted>/<name>.
var hosted = hostedSite()

// The variable is for the tests.
func hostedSite() string {
	if a, err := cleanAddress(os.Getenv("JOURNEY_UPLOADER_SITE")); err == nil {
		return a
	}
	return "https://journeys.visner.org"
}

func siteName() string { return hosted[strings.Index(hosted, "://")+3:] }

// isHosted also when the address has the page's name behind it: settings may have it that way.
func isHosted(address string) bool {
	return address == hosted || strings.HasPrefix(address, hosted+"/")
}

// link is where the page can be seen.
func (c config) link() string {
	if isHosted(c.Address) {
		return hosted + "/" + url.PathEscape(strings.ToLower(c.Player))
	}
	return c.Address
}

// The same rules as the site's own.
var (
	goodName     = regexp.MustCompile(`^[a-z0-9](?:-?[a-z0-9]){2,23}$`)
	goodPassword = regexp.MustCompile(`^journey-[a-z2-9]{32}$`)
	errOtherSite = errors.New("that address isn't on this site")
)

// looksLikePassword: typed at the wrong question, it would be shown again later.
func looksLikePassword(s string) bool {
	return regexp.MustCompile(`(?i)journey-[a-z0-9]{25}`).MatchString(s)
}

// pageName takes a page's name, or its whole address.
func pageName(s string) (string, error) {
	s = strings.ToLower(strings.Trim(strings.TrimSpace(s), `"'<>`))
	if looksLikePassword(s) {
		return "", errors.New("that looks like your password. The name comes first")
	}
	if strings.ContainsAny(s, "/.:") {
		at := s
		if i := strings.Index(at, "://"); i >= 0 {
			at = at[i+3:]
		}
		at, _, _ = strings.Cut(at, "?")
		at, _, _ = strings.Cut(at, "#")
		host, rest, _ := strings.Cut(at, "/")
		if host != "" && host != siteName() {
			return "", errOtherSite
		}
		s = strings.Trim(rest, "/")
		switch s {
		case "", "new", "manage", "admin":
			return "", errors.New("that's the site itself. Your page's address has its name at the end")
		}
	}
	if !goodName.MatchString(s) {
		return "", errors.New("a name has 3 to 24 letters (a to z), numbers or single dashes")
	}
	return s, nil
}

// hostedRefusal says in plain words what the site's no means. Its answers are in the site's src/index.ts.
func hostedRefusal(c config, code int, said string) *pageError {
	has := func(s string) bool { return strings.Contains(said, s) }
	switch {
	case code == 401, code == 403 && has("wrong password"):
		return &pageError{text: "The password isn't right.", answers: true, refused: true, password: true}
	case code == 403 && has("taken down"):
		return &pageError{text: "This page was taken down by the people who run the site. Nothing can be added to it.", answers: true, refused: true}
	case code == 400 && has("unknown player"):
		return &pageError{text: fmt.Sprintf("The password is for another page, not for %q.", c.Player), answers: true, refused: true}
	case code == 429 && has("today"):
		return &pageError{text: "Your page reached its limit for today. The rest can go tomorrow."}
	case code == 429 && has("hour"):
		return &pageError{text: "Your page reached its limit for this hour. The rest can go in an hour."}
	case code == 429:
		return &pageError{text: "The site is busy. Wait a few minutes."}
	case code == 507:
		return &pageError{text: "Your page is full, so new notes don't fit. What's on it stays."}
	case code >= 500:
		return &pageError{text: fmt.Sprintf("The site is busy or has a problem right now (error %d). Wait a few minutes.", code)}
	case said != "":
		return &pageError{text: fmt.Sprintf("The site said no: %s (%d).", said, code)}
	}
	return &pageError{text: fmt.Sprintf("The site gave an answer this program doesn't know (%d). Try again later.", code)}
}

// check asks the page if the name and the password fit, without sending notes.
func check(c config) error {
	_, err := post(c, nil)
	var pe *pageError
	if !isHosted(c.Address) || !errors.As(err, &pe) || !pe.refused || strings.Contains(pe.text, "taken down") {
		return err
	}
	better := *pe
	switch there, known := pageThere(c.Player); {
	case !known:
		return err
	case there && pe.password:
		better.text = fmt.Sprintf("The password isn't right. The page %q is there, so copy the password again, all of it.", c.Player)
	case !there && pe.password:
		better.text = fmt.Sprintf("There's no page called %q, and no page with that password.", c.Player)
	case !there:
		better.text = fmt.Sprintf("There's no page called %q. The password is right, so check the name.", c.Player)
	}
	return &better
}

func pageThere(name string) (there, known bool) {
	r, err := client.Get(hosted + "/api/page/" + url.PathEscape(name))
	if err != nil {
		return false, false
	}
	defer r.Body.Close() // the page itself isn't read
	if r.StatusCode == http.StatusOK {
		return true, true
	}
	var answer struct{ Error string }
	err = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&answer)
	return false, r.StatusCode == http.StatusNotFound && err == nil && strings.Contains(answer.Error, "no page")
}
