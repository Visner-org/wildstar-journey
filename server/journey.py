"""Journey: the story of a WildStar character as a web page.

The Journey add-on writes down what happens in the game, and the uploader sends those notes here:
POST /api/notes {"player": "ada", "lines": [[unixtime, "kind", "text"], ...]}, with the player's key in the
X-Journey-Key header. The same lines may come again: only new ones are kept (time + kind + text). The add-on
trims its own file, so this is the long-term copy: a line missing from a new post is never removed.

This file takes the notes in and works out the story; journey_page.py draws it, journey_fonts.py holds the two
fonts, settings.py reads the settings and guard.py says who may ask. Standard library only, Python 3.9 or newer.

Every player has their own notes; / shows the first one, /?player=<name> another. The notes don't say which
character a line is about, only "who" lines do, so a stretch of play (from one "load" to the next) belongs to
the character named in it, or else to the one before.

    python3 journey.py           start the page
    python3 journey.py newkey    make up a key
    python3 journey.py demo      look at the page with a made-up character

Copyright (C) 2026 Visner-org. GPL-3.0-or-later, see LICENSE.
"""
import hashlib
import hmac
import json
import math
import os
import re
import secrets
import signal
import socket
import socketserver
import sqlite3
import sys
import tempfile
import threading
import time
import unicodedata
from datetime import datetime
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlencode, urlsplit

import journey_page as page
import settings
from guard import body_length, refused

MAX_BODY = 1536 * 1024     # a full send is up to 6000 lines, under 1 MB
MAX_POST_LINES = 10_000
MAX_TEXT = 300
MAX_LINES = 100_000        # per player, about 25,000 fights. Then see make_room()
MAX_VISITORS = 64          # answered at the same time
FIGHT_DAYS = 60
FIRST_TIME = 1_577_836_800   # 2020: anything older is a broken clock
MAX_LEVEL = 50               # the game's own cap; a higher number is a bad line
TOUGH_RANK = 4               # an enemy of this rank or more is a milestone. Ordinary ones and the first boss are rank 3
LONG_GAP = 30 * 60         # nothing noted for this long: away or crashed, not counted as play time
RELOAD_GAP = 120           # a "load" this soon after the last note is a /reloadui: the same stretch goes on
FOLD = {"quest": 3, "creature": 3}   # this many close together become one row that opens
FOLD_GAP = 3 * 3600        # "close together": no longer than this between two of them
KINDS = {"who", "level", "path-level", "quest", "achievement", "challenge", "title", "save", "load", "zone", "world",
         "start", "end", "foe", "kill", "death", "match", "event-start", "event-end", "mark", "past"}
SOMEBODY = ("?", "a player")   # what the add-on writes for a name it doesn't know, or won't tell

cfg = settings.Settings()     # main() puts the real ones here
lock = threading.Lock()       # one writer at a time
building = threading.Lock()   # one page worked out at a time, and `drawn`
drawn = {}   # player -> {"from": what it was made from, "names": characters, "pages": {character: (version, html)}}


# --- Keeping the notes ------------------------------------------------------------------------

def db():
    return sqlite3.connect(str(cfg.data / "journey.db"), timeout=20)


def init():
    cfg.data.mkdir(parents=True, exist_ok=True)
    conn = db()
    with conn:
        # id keeps the order lines were written in, for the ones in the same second
        conn.execute("CREATE TABLE IF NOT EXISTS notes (id INTEGER PRIMARY KEY AUTOINCREMENT, player TEXT NOT NULL, "
                     "t INTEGER NOT NULL, kind TEXT NOT NULL, text TEXT NOT NULL, UNIQUE (player, t, kind, text))")
    conn.close()


def clean_text(s):
    """One line of plain text: no control or text-direction characters, no broken Unicode, not too long."""
    s = "".join(" " if unicodedata.category(c) in ("Cc", "Zl", "Zp") else c for c in s[:MAX_TEXT * 4]
                if unicodedata.category(c) not in ("Cf", "Cs"))
    return " ".join(s.split())[:MAX_TEXT]


def clean_line(line, now):
    """(time, kind, text), or None for a line that can't be right."""
    if not isinstance(line, list) or len(line) != 3:
        return None
    t, kind, text = line
    if isinstance(t, bool) or not isinstance(t, (int, float)) or (isinstance(t, float) and not math.isfinite(t)):
        return None
    if isinstance(text, (int, float)) and not isinstance(text, bool):   # a level may come as a number
        text = str(text)
    if not FIRST_TIME <= t <= now + 600 or not isinstance(kind, str) or kind not in KINDS or not isinstance(text, str):
        return None
    text = clean_text(text)
    return (int(t), kind, text) if text else None


def make_room(conn, player, now):
    """At MAX_LINES, ordinary fights older than FIGHT_DAYS go (nothing on the page needs those lines)."""
    ordinary = " OR ".join(f"text || ' ' LIKE '% rank {n} %'" for n in range(TOUGH_RANK))
    conn.execute(f"DELETE FROM notes WHERE player=? AND t<? AND (kind='start' OR (kind='foe' AND ({ordinary})))",
                 (player, now - FIGHT_DAYS * 86400))


def add_notes(player, lines, now):
    """Keep the new lines; returns how many were new, or None when there's no room left."""
    conn = db()
    try:
        with lock, conn:
            count = lambda: conn.execute("SELECT count(*) FROM notes WHERE player=?", (player,)).fetchone()[0]
            put = lambda: conn.executemany("INSERT OR IGNORE INTO notes (player, t, kind, text) VALUES (?,?,?,?)",
                                           [(player, *line) for line in lines])
            before = count()
            put()
            added = count() - before
            if added and before + added > MAX_LINES:   # lines sent again don't count
                make_room(conn, player, now)
                if count() > MAX_LINES:
                    conn.rollback()
                    return None
            return added
    finally:
        conn.close()


# --- Working out the story --------------------------------------------------------------------

def number(pattern, text):
    m = re.search(pattern, text)
    return int(m.group(1)) if m and len(m.group(1)) < 12 else None


def read_who(text):
    """"Name | Race | Class | Realm | level N" -> a dict; missing parts are left out. None without a name."""
    parts = [p.strip() for p in text.split("|")]
    if len(parts) < 2 or parts[0] in ("", "?"):
        return None
    level = number(r"level (\d+)", parts[-1])
    who = {"name": parts[0], "level": level}
    rest = parts[1:-1] if parts[-1].lower().startswith("level") else parts[1:]
    who.update({k: v for k, v in zip(("race", "class", "realm"), rest) if v and v.lower() not in ("nil", "unknown", "?")})
    return who


def by_character(lines):
    """[(name or None, its lines)], the character played last at the end."""
    owners, cur, stretch = [], None, 0   # stretch: where the current one started
    named = False                        # did this stretch say who it is yet?
    for i, (t, kind, text) in enumerate(lines):
        if kind == "load":
            stretch, named = i, False
        who = read_who(text) if kind == "who" else None
        if who and who["name"] != cur:
            cur = who["name"]
            if not named:
                owners[stretch:] = [cur] * (i - stretch)
        named = named or bool(who)
        owners.append(cur)
    first = next((o for o in owners if o), None)
    chars, last = {}, None
    for owner, line in zip(owners, lines):
        last = owner or first
        chars.setdefault(last, []).append(line)
    if last in chars:
        chars[last] = chars.pop(last)   # played last goes last
    return list(chars.items()), first


PAST = ("achievement", "quest", "title", "lore")


def before_journey(texts, noted):
    """"past" notes ("kind|date or story|name") -> {kind: [{"title", "extra"}]}. What the story tells anyway is
    left out."""
    found = {}
    for text in texts:
        kind, _, rest = text.partition("|")
        extra, sep, name = rest.partition("|")
        kind, extra, name = kind.strip(), extra.strip(), name.strip()
        if kind in PAST and sep and name and (kind, name) not in noted:
            found[kind, name] = extra
    out = {k: [{"title": n, "extra": e} for (kind, n), e in found.items() if kind == k] for k in PAST}
    if out["achievement"]:
        out["achievement"].sort(key=lambda a: a["extra"], reverse=True)   # newest first
    return {k: v for k, v in out.items() if v}


def story(lines, facts):
    """One character's lines -> {"facts", "played", "totals", "chapters" (oldest first)}. A line that doesn't
    fit its kind is left out."""
    facts = dict(facts)
    level = int(facts["level"]) if str(facts.get("level", "")).isdigit() else None
    if level is None:   # the first thing that tells it; a "level 4" line means it was 3 until then
        for _, kind, text in lines:
            n = (read_who(text) or {}).get("level") if kind == "who" else number(r"(\d+)", text) if kind in ("level", "save") else None
            if n and 1 <= n <= MAX_LEVEL:
                level = max(1, n - 1) if kind == "level" else n
                break
    chapters, said = [], set()
    totals = dict.fromkeys(("quests", "foes", "tough", "creatures", "places", "deaths"), 0)
    zones, beaten, foes, zone, played, before, saved = set(), set(), {}, "", 0, None, False

    past, noted = [], set()   # "past" notes aren't play: no time, no chapter

    def chapter(n, t):
        chapters.append({"level": n, "start": t, "end": t, "played": 0, "rows": []})

    def row(kind, title, sub=""):
        chapters[-1]["rows"].append({"t": t, "kind": kind, "title": title, "sub": sub})

    for t, kind, text in lines:
        if kind == "past":
            past.append(text)
            continue
        if not chapters:
            chapter(level, t)
        if before is not None and t - before <= (RELOAD_GAP if kind == "load" or saved else LONG_GAP):
            played += t - before
            chapters[-1]["played"] += t - before
        before, saved = t, kind == "save"
        n = None
        if text == "?":   # the add-on couldn't tell
            continue
        if kind == "who":
            who = read_who(text)
            if who:
                n = who.pop("level")
                facts.update(who)
        elif kind in ("level", "save"):
            n = number(r"(\d+)", text)
        if n and 1 <= n <= MAX_LEVEL and n > (level or 0):
            level = n
            chapter(n, t)
        chapters[-1]["end"] = t
        if kind == "level" and n == level and n not in said:
            said.add(n)
            row("level", f"Level {n}")
        elif kind == "path-level":
            n = number(r"(\d+)", text)
            row("path", f"Path level {n}" if n else text)
        elif kind in ("quest", "achievement", "challenge", "title", "mark"):
            totals["quests"] += kind == "quest"
            noted.add((kind, text))
            row(kind, "A challenge" if (kind, text) == ("challenge", "completed") else text)   # the add-on got no name
        elif kind == "zone":
            name = re.sub(r"^\d+\s*", "", text)
            if name and name != "?":
                zone = name
                if name.lower() not in zones:
                    zones.add(name.lower())
                    totals["places"] += 1
                    row("zone", name)
        elif kind == "foe":
            m = re.match(r"(.+?) id \d+ ", text)
            if m:
                foes[m.group(1)] = {k: number(rf"\b{k} (\d+)", text[m.end():]) for k in ("rank", "level", "health")}
        elif kind == "kill":
            name, sep, by = text.rpartition(" by ")
            if not sep:
                name, by = text, ""
            if name in SOMEBODY or name == facts.get("name"):
                continue
            totals["foes"] += 1
            if name in beaten:
                continue
            beaten.add(name)
            totals["creatures"] += 1
            foe = foes.get(name) or {}
            if (foe.get("rank") or 0) < TOUGH_RANK:
                row("creature", name, f"Level {foe['level']}" if foe.get("level") else "")
            else:
                totals["tough"] += 1
                sub = [f"Rank {foe['rank']}"] + ([f"level {foe['level']}"] if foe["level"] else []) \
                    + ([f"{foe['health']:,} health"] if foe["health"] else []) \
                    + ([f"beaten by {by}"] if by not in ("", *SOMEBODY) and facts.get("name") and by != facts["name"] else [])
                row("kill", name, " · ".join(sub))
        elif kind == "death" and text.endswith("(me)"):
            totals["deaths"] += 1
            row("death", "Knocked out", f"in {zone}" if zone else "")
    # No empty first chapter when the first note is already a higher level
    chapters = [c for c in chapters if c["rows"] or c["played"] >= 60 or c is chapters[-1]]
    facts["level"], facts["zone"] = level, zone or facts.get("zone", "")
    out = {"facts": facts, "played": played, "totals": totals, "chapters": chapters,
            "last": lines[-1][0] if lines else None}
    if before := before_journey(past, noted):
        out["before"] = before
    return out


def fold(rows):
    """Newest first. Quests, and new creatures, that come close together become {"kind": "folded", "of": kind,
    "rows": [...]} at the place of the newest one. Only a bigger moment (a level, a place...) or a break ends a
    group: in play the two kinds take turns, so rows strictly next to each other would hardly ever fold."""
    out, part = [], []

    def close():
        big = {k: [r for r in part if r["kind"] == k] for k in FOLD}
        big = {k: v for k, v in big.items() if len(v) >= FOLD[k]}
        for r in part:
            group = big.get(r["kind"])
            if not group:
                out.append(r)
            elif r is group[0]:
                out.append({"kind": "folded", "of": r["kind"], "rows": group})
        part.clear()

    for r in rows[::-1]:
        if r["kind"] not in FOLD:
            close()
            out.append(r)
            continue
        if part and part[-1]["t"] - r["t"] > FOLD_GAP:
            close()
        part.append(r)
    close()
    return out


def current(player, character=None):
    """(version, html) of a player's page. Worked out again only when a note was added or the day changed."""
    with building:
        conn = db()
        try:
            made_from = (conn.execute("SELECT max(id), count(*) FROM notes WHERE player=?", (player,)).fetchone(),
                         datetime.now(cfg.tz).date())
            old = drawn.get(player)
            if not old or old["from"] != made_from:
                old = drawn[player] = {"from": made_from, "names": None, "pages": {}}
            if old["names"] is not None and character not in old["names"]:
                character = None   # a made-up name is the page everyone gets
            if character in old["pages"]:
                return old["pages"][character]
            lines = conn.execute("SELECT t, kind, text FROM notes WHERE player=? ORDER BY t, id", (player,)).fetchall()
        finally:
            conn.close()
        chars, first = by_character(lines)
        names = old["names"] = [name for name, _ in chars if name]
        if character not in names:
            character = None
        name, mine = next((c for c in chars if c[0] == character), chars[-1]) if character else (chars[-1] if chars else (None, []))
        facts = cfg.known.get(player, {}) if name == first else {}   # these are about the player's first character
        s = story(mine, facts)
        for ch in s["chapters"]:
            ch["rows"] = fold(ch["rows"])
        others = [(n, "?" + urlencode({"player": player, "c": n}), n == name) for n in reversed(names)] if len(names) > 1 else []
        html = page.story_html(s, player, others, cfg.tz)
        version = hashlib.sha256(html.encode()).hexdigest()[:16]
        if len(old["pages"]) > 10:
            old["pages"].clear()
        old["pages"][character] = (version, html)
        return version, html


# --- The server -------------------------------------------------------------------------------

def key_fits(given, players):
    """Is this the key of one of these players? Takes as long for a wrong key as for a right one."""
    digest = lambda s: hashlib.sha256(s.encode("utf-8", "surrogateescape")).digest()
    given, fits = digest(given), False
    for p in players:
        if p in cfg.keys:
            fits |= hmac.compare_digest(given, digest(cfg.keys[p]))
        else:
            fits = True   # only on this computer, see settings.py
    return fits


class Handler(BaseHTTPRequestHandler):
    timeout = 30   # a sender that stops halfway doesn't hold a thread
    server_version, sys_version = "Journey", ""

    def send(self, status, body=b"", kind="text/plain; charset=utf-8", headers=()):
        self.send_response(status)
        self.send_header("Content-Type", kind)
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        for k, v in headers:
            self.send_header(k, v)
        self.end_headers()
        self.wfile.write(body)

    def json(self, data, status=200):
        self.send(status, json.dumps(data).encode(), "application/json")

    def do_GET(self):
        url = urlsplit(self.path)
        if url.path == "/health":
            return self.send(200, b"OK")
        if refused(self.headers, cfg.hosts):
            return self.send(403, b"This page isn't open under this name. Its owner can add the name to the hosts setting.")
        if url.path == "/add":
            return self.send(200, page.add_page(cfg.players, cfg.keys).encode(), "text/html; charset=utf-8",
                             [("Content-Security-Policy", page.ADD_CSP), ("Referrer-Policy", "no-referrer")])
        if url.path not in ("/", "/api/page"):
            return self.send(404, b"Not found")
        q = parse_qs(url.query)
        player = q.get("player", [cfg.players[0]])[0].lower()
        if player not in cfg.players:
            return self.send(404, b"Not found")
        version, html = current(player, q.get("c", [None])[0])
        if url.path == "/":
            return self.send(200, page.full_page(html, version).encode(), "text/html; charset=utf-8",
                             [("Content-Security-Policy", page.CSP), ("Referrer-Policy", "no-referrer")])
        if q.get("v", [""])[0] == version:
            self.send_response(204)
            self.send_header("Cache-Control", "no-store")
            return self.end_headers()
        self.json({"v": version, "html": html})

    def fail(self, status, why):
        """Reads what was sent away first, or the sender sees a broken connection instead of this answer."""
        left = min(body_length(self.headers, 1 << 62), 8 * 1024 * 1024)
        while left > 0 and (got := self.rfile.read(min(left, 65536))):
            left -= len(got)
        self.json({"ok": False, "error": why}, status)

    def do_POST(self):
        if refused(self.headers, cfg.hosts, post=True):
            return self.fail(403, "not allowed from here")
        if urlsplit(self.path).path != "/api/notes":
            return self.fail(404, "not found")
        key = self.headers.get("X-Journey-Key") or ""
        if not key_fits(key, cfg.players):   # a stranger: don't even read it
            return self.fail(403, "wrong key")
        if self.headers.get_content_type() != "application/json":   # another site's page can't send this unasked
            return self.fail(415, "has to be application/json")
        size = body_length(self.headers, MAX_BODY)
        if size < 0:
            return self.fail(413, "too big")
        raw = self.rfile.read(size)
        fail = lambda status, why: self.json({"ok": False, "error": why}, status)
        try:
            data = json.loads(raw)
        except (ValueError, RecursionError):
            return fail(400, "not JSON")
        if not isinstance(data, dict) or not isinstance(data.get("lines"), list) or len(data["lines"]) > MAX_POST_LINES:
            return fail(400, "need a player and a list of lines")
        player = data.get("player")
        if not isinstance(player, str) or player.lower() not in cfg.players:
            return fail(400, "unknown player")
        player = player.lower()
        if not key_fits(key, [player]):
            return fail(403, "wrong key")
        now = time.time()
        lines = [c for c in (clean_line(line, now) for line in data["lines"]) if c]
        added = add_notes(player, lines, now) if lines else 0
        if added is None:
            print(f"{player} is at {MAX_LINES} notes; new ones refused", flush=True)
            return fail(507, "no room left")
        self.json({"ok": True, "added": added, "skipped": len(data["lines"]) - len(lines)})

    def log_message(self, fmt, *args):
        pass   # no access log


class Server(ThreadingHTTPServer):
    # On Windows this would let two programs share the port
    allow_reuse_address = os.name != "nt"

    def __init__(self, address):
        if ":" in address[0]:
            self.address_family = socket.AF_INET6
        self.room = threading.BoundedSemaphore(MAX_VISITORS)
        super().__init__(address, Handler)

    def server_bind(self):   # without looking up this computer's name, which can take long
        socketserver.TCPServer.server_bind(self)
        self.server_name, self.server_port = self.server_address[:2]

    def process_request(self, request, client_address):
        if not self.room.acquire(blocking=False):
            return self.shutdown_request(request)
        try:
            super().process_request(request, client_address)
        except BaseException:
            self.room.release()
            raise

    def process_request_thread(self, request, client_address):
        try:
            super().process_request_thread(request, client_address)
        finally:
            self.room.release()

    def handle_error(self, request, client_address):
        if not isinstance(sys.exc_info()[1], (ConnectionError, TimeoutError)):   # a visitor who left early is fine
            super().handle_error(request, client_address)


def serve(new):
    global cfg
    cfg = new
    drawn.clear()
    init()
    return Server((cfg.listen, cfg.port))


def run(new):
    server = serve(new)
    host = "localhost" if settings.is_local(cfg.listen) or cfg.listen in ("0.0.0.0", "::") else cfg.listen
    host = f"[{host}]" if ":" in host else host
    print(f"Your page: http://{host}:{server.server_port}/", flush=True)
    for p in cfg.players[1:]:
        print(f"      and: http://{host}:{server.server_port}/?player={p}", flush=True)
    print(f"Player name{'s' if len(cfg.players) > 1 else ''} for the uploader: {', '.join(cfg.players)}", flush=True)
    print("Stop with Ctrl+C.", flush=True)
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(0))
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()


def demo(new):
    """The page with a made-up character, in a folder that goes away again."""
    import demo as made_up
    with tempfile.TemporaryDirectory(prefix="journey-demo-") as folder:
        new = settings.Settings(["demo"], known={"demo": made_up.KNOWN}, listen="127.0.0.1", port=new.port, data=folder)
        serve(new).server_close()   # makes the empty notes
        add_notes("demo", made_up.notes(int(time.time())), time.time())
        run(new)


def main(args):
    if args == ["newkey"]:
        return print(secrets.token_urlsafe(24))
    if args not in ([], ["demo"]):
        sys.exit("Use: python3 journey.py, or with newkey or demo after it.")
    try:
        new = settings.load()
        demo(new) if args else run(new)
    except settings.SettingsError as e:
        sys.exit(f"Settings: {e}")
    except OSError as e:
        sys.exit(f"Can't start: {e}")


if __name__ == "__main__":
    main(sys.argv[1:])
