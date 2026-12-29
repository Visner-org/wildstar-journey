#!/usr/bin/env python3
"""The built program from start to end against a pretend page: testing/e2e.py linux|wine

Everything is in a temp folder: HOME, the game's folder, and for wine a fresh prefix. On Linux a
pretend systemctl is used, so the real one never hears of it. Needs ./build.sh first."""
import http.server, json, os, re, shutil, subprocess, sys, tarfile, tempfile, threading, time
from pathlib import Path

HERE = Path(__file__).resolve().parent
WINE = sys.argv[1:] == ["wine"]
got, mode = [], ["ok"]


class Page(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        data = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        got.append((self.path, self.headers.get("X-Journey-Key"), data))
        status, answer = 200, {"ok": True, "added": len(data["lines"])}
        if mode[0] == "down":
            status, answer = 503, {}
        elif data["player"] != "tester":
            status, answer = 400, {"ok": False, "error": "unknown player"}
        body = json.dumps(answer).encode()
        self.send_response(status)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *a):
        pass


web = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Page)
threading.Thread(target=web.serve_forever, daemon=True).start()
URL = f"http://127.0.0.1:{web.server_port}"

NAME, PASSWORD, uploads = "testa", "journey-" + "ab23" * 8, []


class Site(http.server.BaseHTTPRequestHandler):
    """The few answers of the hosted site that the setup needs, with one page."""
    def say(self, status, **answer):
        body = json.dumps({"ok": status == 200, **answer}).encode()
        self.send_response(status)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        self.say(200) if self.path == f"/api/page/{NAME}" else self.say(404, error="no page with that name")

    def do_POST(self):
        data = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        if self.headers.get("X-Journey-Key") != PASSWORD:
            return self.say(403, error="wrong password")
        if data["player"] != NAME:
            return self.say(400, error="unknown player for this key")
        uploads.append(data["lines"])
        self.say(200, added=len(data["lines"]))

    def log_message(self, *a):
        pass


site = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Site)
threading.Thread(target=site.serve_forever, daemon=True).start()
SITE = f"http://127.0.0.1:{site.server_port}"
XML = '<?xml version="1.0" encoding="UTF-8"?>\n<Document><N K="lines" T="t">%s</N></Document>'
notes = lambda *rows: XML % "".join(f'<N F="{i}" T="s" V="{r}"/>' for i, r in enumerate(rows, 1))


def wait(what, check, limit=30):
    end = time.time() + limit
    while not check():
        assert time.time() < end, f"never happened: {what}"
        time.sleep(0.2)
    print("ok:", what)


with tempfile.TemporaryDirectory(prefix="journey-e2e-") as tmp:
    tmp = Path(tmp)
    home = tmp / "home dir"
    home.mkdir()
    name = "windows" if WINE else "linux"
    (tmp / "download").mkdir()
    if WINE:
        shutil.copy(HERE.parent / "dist/journey-uploader-windows.exe", tmp / "download/journey-uploader.exe")
    else:
        with tarfile.open(HERE.parent / "dist/journey-uploader-linux.tar.gz") as t:
            t.extractall(tmp / "download", filter="data")
    exe = tmp / "download" / ("journey-uploader.exe" if WINE else "journey-uploader")
    exe.chmod(0o755)
    keep = {k: os.environ[k] for k in ("PATH", "LANG", "TMPDIR") if k in os.environ}
    env = {**keep, "HOME": str(home), "JOURNEY_UPLOADER_EVERY": "1s", "JOURNEY_UPLOADER_SITE": SITE, "XDG_RUNTIME_DIR": str(tmp)}   # no display on purpose
    if WINE:
        env |= {"WINEPREFIX": str(tmp / "prefix"), "WINEDEBUG": "-all", "WINEDLLOVERRIDES": "mscoree,mshtml,winemenubuilder.exe="}
        subprocess.run(["wineboot", "-i"], env=env, capture_output=True, timeout=300, check=True)
        # Windows are made but never shown.
        subprocess.run(["wine", "reg", "add", r"HKCU\Software\Wine\Drivers", "/v", "Graphics", "/d", "null", "/f"], env=env,
                       capture_output=True, timeout=60, check=True)
        roaming = next(p for p in (tmp / "prefix/drive_c/users").glob("*/AppData/Roaming") if not {"Public", "Default"} & set(p.parts))
        game, own = roaming / "NCSOFT/WildStar", roaming / "journey-uploader"
        run = ["wine", str(exe)]
    else:
        game = home / ".wine/drive_c/users/me/AppData/Roaming/NCSOFT/WildStar"
        own = home / ".config/journey-uploader"
        run = [str(exe)]
        (tmp / "bin").mkdir()
        env["PATH"] = f"{tmp}/bin:{env['PATH']}"
        fake = tmp / "bin/systemctl"
        fake.write_text(f"""#!/usr/bin/env python3
import os, re, shlex, subprocess, sys
from pathlib import Path
Path({str(tmp / 'calls')!r}).open("a").write(" ".join(sys.argv[1:]) + "\\n")
unit = Path(os.environ["HOME"], ".config/systemd/user/journey-uploader.service")
link = unit.parent / "default.target.wants" / unit.name
if "enable" in sys.argv:
    link.parent.mkdir(exist_ok=True); link.symlink_to(unit) if not link.is_symlink() else None
    subprocess.Popen(shlex.split(re.search("ExecStart=(.*)", unit.read_text())[1]), start_new_session=True,
                     stdin=-3, stdout=-3, stderr=-3)
if "disable" in sys.argv: link.unlink(missing_ok=True)
""")
        fake.chmod(0o755)

    def go(cmd, *answers, code=0):
        # Files, not pipes: under Wine the copy that stays keeps a pipe open.
        said = tmp / "said"
        (tmp / "answers").write_text("".join(a + "\n" for a in answers))
        with open(tmp / "answers") as i, open(said, "w") as o:
            try:
                r = subprocess.run([*run, *cmd.split()], stdin=i, stdout=o, stderr=o, env=env, timeout=90, cwd=tmp)
            finally:
                text = said.read_text(errors="replace")
                print(f"--- {cmd or '(double-click)'}\n{text.strip()}\n---")
        assert r.returncode == code, r.returncode
        return text

    def startup():
        if WINE:
            r = subprocess.run(["wine", "reg", "query", r"HKCU\Software\Microsoft\Windows\CurrentVersion\Run"],
                               env=env, text=True, capture_output=True)
            m = re.search(r"JourneyUploader\s+REG_SZ\s+(.*)", r.stdout)
            return m and m[1].strip()
        unit = home / ".config/systemd/user/journey-uploader.service"
        return unit.exists() and re.search("ExecStart=(.*)", unit.read_text())[1]

    def background():
        """The command lines of the copies that keep running, only from this test's folder."""
        out = []
        for p in Path("/proc").glob("[0-9]*"):
            try:
                line = (p / "cmdline").read_bytes().replace(b"\0", b" ").decode(errors="replace").strip()
                if f"HOME={home}".encode() in (p / "environ").read_bytes().split(b"\0") and \
                        "journey-uploader" in line and re.search(r'"? run$', line):
                    out.append(line)
            except OSError:
                pass
        return out

    try:
        game.mkdir(parents=True)
        assert "Not set up" in go("status", code=1)

        # First run with a hosted page, as a double-click: a wrong password, a wrong name, then right.
        out = go("", "", f"{SITE}/Nobody", "journey-" + "z" * 32, "", "", "", PASSWORD, "", "", NAME, "", "", "")
        assert 'no page called "nobody", and' in out and "password is right, so check the name" in out, out
        assert "IT WORKED" in out and "running now" in out and f"Your page: {SITE}/{NAME}" in out, out
        assert "WHAT HAPPENS NOW" in out and PASSWORD not in out + go("status") + (own / "log.txt").read_text(), out
        assert json.loads((own / "settings.json").read_text())["address"] == SITE and uploads and not got
        go("uninstall", "y", "y")
        wait("the first one is gone", lambda: not background() and not own.exists())

        # First run on an own server: a wrong name first, then the right one; nothing to send yet.
        out = go("setup", "2", "ftp://x", URL + "/", "wrong", "key-1", "", "", "", "tester", "", "y")
        assert "doesn't know that player" in out and "IT WORKED" in out and "running now" in out, out
        assert got[-1] == ("/api/notes", "key-1", {"player": "tester", "lines": []}), got
        assert (game / "Addons/Journey/toc.xml").read_bytes() == (HERE.parents[1] / "addon/Journey/toc.xml").read_bytes()
        assert (game / "Addons/Journey/Journey.lua").exists()
        assert "journey-uploader" in startup() and startup().endswith('" run'), startup()
        print("start-up entry:", startup())
        assert len(background()) == 1, background()
        assert "Running now        yes" in go("status")
        go("run")   # a second one leaves
        assert len(background()) == 1, background()

        # The game saves notes: they go out, without other players.
        n = len(got)
        f = game / "AddonSaveData/acct one/Journey_0_Acct.xml"
        f.parent.mkdir(parents=True)
        f.write_text(notes("1798422800;who;Me Too | Human | Esper | R | level 3", "1798422801;shape;x",
                           "1798422802;foe;Rat id 5 type NonPlayer rank 1 level 3 health 9",
                           "1798422803;foe;Some One id 5 type Player rank 1 level 3 health 9",
                           "1798422804;kill;Rat by Me Too", "1798422805;kill;Rat by Some One", "1798422806;death;Some One",
                           "1798422807;zone;12 Caf\u00e9 &amp; Bar"), encoding="utf-8")
        wait("new notes are sent", lambda: len(got) > n)
        assert [l[1:] for l in got[-1][2]["lines"]] == [
            ["who", "Me Too | Human | Esper | R | level 3"], ["foe", "Rat id 5 type NonPlayer rank 1 level 3 health 9"],
            ["kill", "Rat by Me Too"], ["kill", "Rat by ?"], ["zone", "12 Caf\u00e9 & Bar"]], got[-1]
        n = len(got)
        time.sleep(4)
        assert len(got) == n, "unchanged: not sent again"

        # Half a file, then the page down and back.
        f.write_text("<Document><N")
        time.sleep(3)
        assert len(got) == n, "half a file isn't sent"
        mode[0] = "down"
        g = game / "AddonSaveData/acct two/Journey_0_Acct.xml"
        g.parent.mkdir()
        g.write_text(notes("1798422999;level;4"))
        wait("it keeps trying while the page is down", lambda: len(got) >= n + 3)
        assert "error 503" in go("status")
        assert "NOT SENT" in go("send", code=1)
        mode[0] = "ok"
        wait("page back: sent", lambda: "Problem" not in go("status"))
        assert got[-1][2]["lines"] == [[1798422999, "level", "4"]]
        assert "IT WORKED: sent 1 note," in go("send")
        log = (own / "log.txt").read_text()
        assert log.count("503") == 1, log

        # Opened again: the menu. Setup again while it runs, keeping every answer.
        assert "IT WORKED" in go("", "1", "5", "")
        out = go("", "2", "", "", "", "", "", "5", "")
        assert "there already" in out and "running now" in out, out
        assert len(background()) == 1 and got[-1][1] == "key-1"
        shutil.copy(own / "settings.json", tmp / "settings")

        if WINE:   # double-clicked: no input or output, its own window
            env2 = {**env, "GOOS": "windows", "GOARCH": "amd64", "CGO_ENABLED": "0", "HOME": os.environ["HOME"]}
            subprocess.run(["go", "build", "-o", tmp / "winkeys.exe", "./testing/winkeys"], cwd=HERE.parent, env=env2, check=True)
            n = len(got)
            r = subprocess.run(["wine", str(tmp / "winkeys.exe"), str(exe).replace("/", "\\").join(["Z:", ""]), "1", "5", ""],
                               env=env, text=True, capture_output=True, timeout=90)
            print("--- its own window\n" + r.stdout + "---")
            assert "IT WORKED" in r.stdout and "ended: true" in r.stdout and len(got) == n + 1, (r.stdout, r.stderr)

        # Gone again; the notes stay.
        go("uninstall", "n")
        assert startup()
        out = go("uninstall", "y", "y")
        assert "Removed." in out and not startup(), out
        assert not own.exists(), list(own.iterdir())
        assert not (game / "Addons/Journey").exists() and f.exists() and g.exists()
        wait("nothing keeps running", lambda: not background())
        n = len(got)
        g.write_text(notes("1798423999;level;5"))
        time.sleep(3)
        assert len(got) == n
        if not WINE:
            print((tmp / "calls").read_text())
    finally:
        shutil.rmtree(own, ignore_errors=True)   # its settings gone: a copy still running ends by itself
        time.sleep(2)
        if WINE:   # only this test's own prefix
            subprocess.run(["wineserver", "-k"], env=env, timeout=60)
print(f"{name}: all OK")
