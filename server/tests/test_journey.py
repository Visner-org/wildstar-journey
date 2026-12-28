"""python3 -m unittest discover -s server/tests"""
import http.client
import json
import os
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from datetime import timezone
from pathlib import Path

SERVER = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(SERVER))
import demo
import guard
import journey
import settings
from settings import Settings, SettingsError

KEY, OTHER = "ada-key-0123456789", "bob-key-0123456789"
T = 1_700_000_000


class Page(unittest.TestCase):
    """A real server on a free port."""
    settings = dict(players=["ada", "bob"], keys={"ada": KEY, "bob": OTHER}, hosts=["journey.example.org"])

    def setUp(self):
        self.folder = tempfile.TemporaryDirectory()
        self.server = journey.serve(Settings(port=0, data=self.folder.name, **self.settings))
        self.thread = threading.Thread(target=self.server.serve_forever, args=(0.02,))
        self.thread.start()
        self.port = self.server.server_port

    def tearDown(self):
        self.server.shutdown()
        self.thread.join()
        self.server.server_close()
        self.folder.cleanup()

    def ask(self, method, path, body=None, **headers):
        c = http.client.HTTPConnection("127.0.0.1", self.port, timeout=20)
        c.request(method, path, body, {k.replace("_", "-"): v for k, v in headers.items()})
        r = c.getresponse()
        raw = r.read()
        c.close()
        return r.status, raw.decode(), r.headers

    def post(self, lines, player="ada", key=KEY, **headers):
        headers = {"Content_Type": "application/json", **({"X_Journey_Key": key} if key else {}), **headers}
        status, body, _ = self.ask("POST", "/api/notes", json.dumps({"player": player, "lines": lines}), **headers)
        return status, json.loads(body)

    def test_notes_become_the_page(self):
        lines = [[T, "who", "Fern | Aurin | Medic | Test | level 3"], [T + 9, "zone", "7 Button Hill"], [T + 20, "quest", "<b>Hi</b>"]]
        self.assertEqual(self.post(lines), (200, {"ok": True, "added": 3, "skipped": 0}))
        self.assertEqual(self.post(lines + [["x"], [T, "nonsense", "x"]]), (200, {"ok": True, "added": 0, "skipped": 2}))
        status, html, headers = self.ask("GET", "/")
        self.assertEqual(status, 200)
        for words in ("Fern", "Button Hill", "&lt;b&gt;Hi&lt;/b&gt;"):
            self.assertIn(words, html)
        self.assertIn("default-src 'none'", headers["Content-Security-Policy"])
        self.assertNotIn("Fern", self.ask("GET", "/?player=bob")[1])
        self.assertEqual(self.ask("GET", "/?player=eve")[0], 404)

    def test_page_asks_for_news(self):
        new = json.loads(self.ask("GET", "/api/page")[1])
        self.assertEqual(self.ask("GET", "/api/page?v=" + new["v"])[0], 204)
        self.post([[T, "level", "4"]])
        self.assertEqual(self.ask("GET", "/api/page?v=" + new["v"])[0], 200)

    def test_keys(self):
        for key in (None, "", "wrong-key-0123456789", KEY + "x", KEY[:-1], OTHER, "\xe9" * 20):
            self.assertEqual(self.post([[T, "level", "4"]], key=key)[0], 403, key)
        self.assertEqual(self.post([], "bob", OTHER)[0], 200)
        self.assertEqual(self.post([], "ADA")[0], 200)
        self.assertEqual(self.post([], "eve"), (400, {"ok": False, "error": "unknown player"}))

    def test_a_stranger_gets_an_answer_to_a_big_post(self):
        self.assertEqual(self.ask("POST", "/api/notes", b"x" * 3_000_000, Content_Type="application/json")[0], 403)
        self.assertEqual(self.ask("POST", "/api/notes", b"x" * 3_000_000, Content_Type="application/json", X_Journey_Key=KEY)[0], 413)

    def test_bad_posts(self):
        send = lambda body: self.ask("POST", "/api/notes", body, Content_Type="application/json", X_Journey_Key=KEY)[0]
        for body in ("", "{", "[]", "[" * 100_000, '{"player": "ada"}', '{"player": 1, "lines": []}', '{"player": "ada", "lines": {}}'):
            self.assertEqual(send(body), 400, body[:40])
        self.assertEqual(self.post([[1e400, "level", "4"], [True, "level", "4"], [T, "level", None], [T, ["level"], "4"]])[1]["skipped"], 4)

    def test_other_sites_are_kept_out(self):
        mine = f"127.0.0.1:{self.port}"
        self.assertEqual(self.ask("GET", "/", Host="evil.example")[0], 403)
        self.assertEqual(self.ask("GET", "/api/page", Host=f"evil.example:{self.port}")[0], 403)
        self.assertEqual(self.ask("GET", "/", Host="journey.example.org")[0], 200)
        self.assertEqual(self.ask("GET", "/", Host=f"localhost:{self.port}")[0], 200)
        self.assertEqual(self.ask("GET", "/health", Host="evil.example")[0], 200)
        self.assertEqual(self.post([], Host="evil.example")[0], 403)
        self.assertEqual(self.post([], Origin="https://evil.example")[0], 403)
        self.assertEqual(self.post([], Origin="null")[0], 403)
        self.assertEqual(self.post([], Sec_Fetch_Site="cross-site")[0], 403)
        self.assertEqual(self.post([], Content_Type="text/plain")[0], 415)
        self.assertEqual(self.post([], Origin=f"http://{mine}")[0], 200)

    def test_full(self):
        self.addCleanup(setattr, journey, "MAX_LINES", journey.MAX_LINES)
        journey.MAX_LINES = 3
        self.assertEqual(self.post([[T + i, "quest", "x"] for i in range(3)])[0], 200)
        self.assertEqual(self.post([[T + 9, "quest", "x"]])[0], 507)
        self.assertEqual(self.post([[T, "quest", "x"]])[0], 200)

    def test_too_many_visitors(self):
        for _ in range(journey.MAX_VISITORS):
            self.server.room.acquire()
        with self.assertRaises((http.client.HTTPException, ConnectionError)):
            self.ask("GET", "/health")
        for _ in range(journey.MAX_VISITORS):
            self.server.room.release()
        self.assertEqual(self.ask("GET", "/health")[0], 200)


class PageWithoutKey(Page):
    """On this computer only, without a key, everything else works the same."""
    settings = dict(players=["me"])

    def test_notes_become_the_page(self):
        self.assertEqual(self.post([[T, "level", "4"]], "me", None)[1]["added"], 1)
        self.assertEqual(self.post([], "me", None, Origin="https://evil.example")[0], 403)
        self.assertEqual(self.post([], "me", None, Content_Type="text/plain")[0], 415)

    test_keys = test_bad_posts = test_other_sites_are_kept_out = test_full = test_page_asks_for_news = None
    test_a_stranger_gets_an_answer_to_a_big_post = test_too_many_visitors = None


class Story(unittest.TestCase):
    def test_demo(self):
        chars, first = journey.by_character(demo.notes(int(time.time())))
        self.assertEqual([c[0] for c in chars], [first])
        s = journey.story(chars[0][1], demo.KNOWN)
        self.assertEqual((s["facts"]["level"], s["facts"]["race"], s["facts"]["faction"]), (7, "Aurin", "Exile"))
        self.assertEqual((s["totals"]["quests"], s["totals"]["tough"], s["totals"]["deaths"], s["totals"]["places"]), (13, 3, 1, 6))
        self.assertEqual([c["level"] for c in s["chapters"]], [3, 4, 5, 6, 7])

    def test_other_players_are_not_creatures(self):
        lines = [(T, "who", "Fern | Aurin | Medic | Test | level 3"), (T + 1, "kill", "a player by Fern"), (T + 2, "kill", "Puffling by a player")]
        s = journey.story(lines, {})
        self.assertEqual([r["title"] for c in s["chapters"] for r in c["rows"]], ["Puffling"])

    def test_two_characters(self):
        lines = [(T, "load", "x"), (T + 1, "zone", "1 A"), (T + 2, "who", "Fern | Aurin | Medic | Test | level 3"),
                 (T + 99999, "load", "x"), (T + 100000, "who", "Moss | Granok | Warrior | Test | level 8"), (T + 100001, "quest", "Q")]
        chars, first = journey.by_character(lines)
        self.assertEqual([(n, len(own)) for n, own in chars], [("Fern", 3), ("Moss", 3)])
        self.assertEqual(first, "Fern")

    def test_text_is_cleaned(self):
        self.assertEqual(journey.clean_text("a\u202eb\x00c\ud800 \n d"), "ab c d")


class SettingsTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name)

    def load(self, ini=None, **env):
        if ini is not None:
            (self.folder / "journey.ini").write_text(ini, encoding="utf-8-sig")   # as Notepad may save it
        return settings.load({"JOURNEY_" + k: v for k, v in env.items()}, self.folder)

    def test_nothing_set(self):
        s = self.load()
        self.assertEqual((s.players, s.listen, s.port, s.tz), (["me"], "127.0.0.1", 5087, None))

    def test_file(self):
        s = self.load(f"[page]\nlisten=0.0.0.0\nport=6000\nhosts=a.example, .b.example\ndata=here\n[player Ada]\nkey={KEY}\nknown=faction=Exile, level=3\n[player bob]\nkey={OTHER}%\n")
        self.assertEqual((s.players, s.port, s.hosts), (["ada", "bob"], 6000, ["a.example", ".b.example"]))
        self.assertEqual((s.keys["bob"], s.known), (OTHER + "%", {"ada": {"faction": "Exile", "level": "3"}}))
        self.assertEqual(s.data, self.folder / "here")

    def test_variables_win(self):
        s = self.load(f"[page]\nport=6000\n[player ada]\nkey={KEY}", PORT="7000", PLAYERS="Bob", KEYS=f"bob={OTHER}==", KNOWN="bob: race=Mechari")
        self.assertEqual((s.port, s.players, s.keys, s.known), (7000, ["bob"], {"bob": OTHER + "=="}, {"bob": {"race": "Mechari"}}))

    def test_the_example_file_works(self):
        s = self.load((SERVER / "journey.ini.example").read_text(encoding="utf-8"))
        self.assertEqual((s.players, s.keys, s.known), (["me"], {}, {"me": {"faction": "Exile"}}))

    def test_no_key_no_visitors(self):
        for env in ({"LISTEN": "0.0.0.0"}, {"LISTEN": "::"}, {"LISTEN": "192.0.2.1"}, {"LISTEN": "example"}, {"HOSTS": "a.example"},
                    {"LISTEN": "0.0.0.0", "PLAYERS": "ada,bob", "KEYS": f"ada={KEY}"}):
            with self.assertRaises(SettingsError, msg=env):
                self.load(**env)
        for listen in ("localhost", "127.0.0.1", "::1"):
            self.load(LISTEN=listen)

    def test_mistakes_are_told_without_the_key(self):
        for env in ({"KEYS": KEY}, {"KEYS": f"eve={KEY}"}, {"KEYS": "me=short"}, {"PORT": "x"}, {"PORT": "70000"}, {"TIMEZONE": "Mars/Base"},
                    {"TIMEZONE": "../x"}, {"KNOWN": "me: size=big"}, {"HOSTS": "https://a.example"}, {"PLAYERS": "a b"}, {"CONFIG": "/not/there.ini"}):
            with self.assertRaises(SettingsError, msg=env) as e:
                self.load(**env)
            self.assertNotIn(KEY, str(e.exception))
        for ini in (f"[player me]\n{KEY}\n", f"key={KEY}", f"[player me]\nkey={KEY}\nkey={KEY}", "[else]\n", "[page]\nprot=1", f"[page]\n[page]\n{KEY}"):
            with self.assertRaises(SettingsError, msg=ini) as e:
                self.load(ini)
            self.assertNotIn(KEY, str(e.exception))

    def test_time_zone(self):
        self.assertEqual(settings.Settings().tz, None)
        try:
            self.assertEqual(str(self.load(TIMEZONE="Europe/Berlin").tz), "Europe/Berlin")
        except SettingsError as e:   # Windows without tzdata
            self.assertIn("tzdata", str(e))
        self.assertEqual(journey.page.clock(T, timezone.utc), "10:13 PM")


class Guard(unittest.TestCase):
    def test_names(self):
        hosts = ["journey.example.org", ".home.example"]
        for host in ("localhost", "localhost:5087", "my-pc:80", "127.0.0.1:5087", "[::1]:5087", "[::1]", "192.0.2.7",
                     "journey.example.org", "JOURNEY.example.org:443", "a.home.example"):
            self.assertFalse(guard.refused({"Host": host}, hosts), host)
        for host in ("", "evil.example", "x.journey.example.org", "journey.example.org.evil.example", "home.example", "evilhome.example",
                     "localhost.evil.example", "127.0.0.1.evil.example", "a@localhost", "localhost:x", "localhost/x", "[::1", "a b", "localhost:99999"):
            self.assertTrue(guard.refused({"Host": host}, hosts), host)


class Program(unittest.TestCase):
    """The program itself, as people start it."""

    def start(self, *args, **env):
        env = {**{k: v for k, v in os.environ.items() if not k.startswith("JOURNEY_")}, "PYTHONUNBUFFERED": "1", **env}
        return subprocess.Popen([sys.executable, str(SERVER / "journey.py"), *args], env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)

    def test_newkey(self):
        p = self.start("newkey")
        key = p.communicate(timeout=30)[0].strip()
        Settings(["ada"], {"ada": key}, listen="0.0.0.0")

    def test_add_page(self):
        html = journey.page.add_page(["ada", "bob"], True)
        self.assertIn("<option>bob</option>", html)
        self.assertIn('id="key"', html)
        self.assertNotIn('id="key"', journey.page.add_page(["ada"], {}))
        self.assertNotIn("<b>x", journey.page.add_page(["<b>x"], {}))

    def test_wont_open_up_without_a_key(self):
        p = self.start(JOURNEY_LISTEN="0.0.0.0", JOURNEY_PORT="0", JOURNEY_PLAYERS="ada")
        out = p.communicate(timeout=30)[0]
        self.assertEqual(p.returncode, 1)
        self.assertIn("No key for: ada", out)

    def test_demo(self):
        p = self.start("demo", JOURNEY_PORT="0")
        self.addCleanup(p.stdout.close)
        self.addCleanup(p.wait, 20)
        self.addCleanup(p.terminate)
        address = p.stdout.readline().split("http://")[1].strip().rstrip("/")
        c = http.client.HTTPConnection(address, timeout=20)
        c.request("GET", "/")
        html = c.getresponse().read().decode()
        c.close()
        self.assertIn("Tilly Copperwhisk", html)


if __name__ == "__main__":
    unittest.main()
