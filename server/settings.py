"""The settings: from journey.ini next to the program, and from JOURNEY_... variables, which win."""
import configparser
import ipaddress
import os
import re
from pathlib import Path
from zoneinfo import ZoneInfo

HERE = Path(__file__).resolve().parent
MIN_KEY = 16
FACTS = ("faction", "race", "class", "level", "realm", "zone")
VARIABLES = ("CONFIG", "PLAYERS", "KEYS", "KNOWN", "TIMEZONE", "LISTEN", "PORT", "HOSTS", "DATA_DIR")


class SettingsError(Exception):
    """Something in the settings is wrong; the text says what, for the person who wrote them."""


def is_local(listen):
    """Can only this computer reach it there?"""
    if listen.lower() == "localhost":
        return True
    try:
        return ipaddress.ip_address(listen).is_loopback
    except ValueError:
        return False


def words(raw):
    return [w.strip() for w in raw.split(",") if w.strip()]


def pairs(raw, what):
    """"a=1, b=2" -> {"a": "1", "b": "2"}"""
    out = {}
    for part in words(raw):
        name, sep, value = part.partition("=")
        if not sep or not name.strip() or not value.strip():
            raise SettingsError(f"{what}: this isn't name=value, separated by commas.")   # not shown: it may be a key
        out[name.strip().lower()] = value.strip()
    return out


def facts(raw, what):
    out = pairs(raw, what)
    for name in out:
        if name not in FACTS:
            raise SettingsError(f"{what}: \"{name}\" isn't one of {', '.join(FACTS)}.")
    return out


class Settings:
    """players: names, the first one is the page at /. keys: player -> key. known: player -> facts."""

    def __init__(self, players=("me",), keys=None, known=None, timezone="", listen="127.0.0.1", port=5087, hosts=(), data=None):
        self.players = list(dict.fromkeys(p.strip().lower() for p in players))
        self.keys, self.known = dict(keys or {}), dict(known or {})
        self.listen, self.data = listen, Path(data or HERE / "data")
        self.hosts = [h.strip().lower() for h in hosts]
        if not self.players:
            raise SettingsError("There has to be at least one player.")
        for p in self.players:
            if not re.fullmatch(r"[\w-]{1,40}", p):
                raise SettingsError(f"The player name \"{p}\" can only have letters, digits, - and _.")
        for name in (*self.keys, *self.known):
            if name not in self.players:
                raise SettingsError(f"There's a key or fact for \"{name}\", but no player with that name.")
        for player, key in self.keys.items():
            if len(key) < MIN_KEY or not key.isascii() or not key.isprintable() or " " in key:
                raise SettingsError(f"The key of \"{player}\" needs at least {MIN_KEY} letters and digits, without spaces. "
                                    "\"python3 journey.py newkey\" makes one.")
        for h in self.hosts:
            if not re.fullmatch(r"\.?[a-z0-9_-]+(\.[a-z0-9_-]+)*", h):
                raise SettingsError(f"hosts: \"{h}\" has to be a name like journey.example.org, without https:// or a port.")
        try:
            self.port = int(port)
        except ValueError:
            self.port = -1
        if not 0 <= self.port <= 65535:
            raise SettingsError("The port has to be a number from 1 to 65535.")
        try:
            self.tz = ZoneInfo(timezone) if timezone else None   # None: the computer's own clock
        except (OSError, ValueError, KeyError):   # KeyError: ZoneInfoNotFoundError
            raise SettingsError(f"The time zone \"{timezone}\" isn't known here. Write it like Europe/Berlin, or leave it empty for "
                                "this computer's own clock. (Windows only knows the names after: pip install tzdata)") from None
        open_players = [p for p in self.players if p not in self.keys]
        if open_players and (self.hosts or not is_local(listen)):
            raise SettingsError(f"No key for: {', '.join(open_players)}. Without a key anyone could add notes, so the page only "
                                "opens to other computers when every player has one. \"python3 journey.py newkey\" makes one.")


def load(env=os.environ, folder=HERE):
    env = {k: env.get("JOURNEY_" + k, "").strip() for k in VARIABLES}
    path = Path(env["CONFIG"] or Path(folder) / "journey.ini")
    ini = configparser.ConfigParser(interpolation=None)
    if path.exists() or env["CONFIG"]:
        try:
            ini.read_string(path.read_text(encoding="utf-8-sig"))
        except OSError as e:
            raise SettingsError(f"Can't read {path}: {e.strerror}.") from None
        except UnicodeDecodeError:
            raise SettingsError(f"{path.name} has to be saved as UTF-8.") from None
        except configparser.Error as e:   # its own text can quote a line with a key in it
            line = getattr(e, "lineno", None) or (getattr(e, "errors", None) or [(None,)])[0][0]
            raise SettingsError(f"{path.name} has a mistake" + (f" in line {line}." if line else ".")) from None
    page, players, keys, known = {}, [], {}, {}
    for section in ini.sections():
        kind, _, name = section.partition(" ")
        name, values = name.strip().lower(), ini[section]
        if kind == "page" and not name:
            page, allowed = values, ("timezone", "listen", "port", "hosts", "data")
        elif kind == "player" and name:
            allowed = ("key", "known")
            players.append(name)
            if values.get("key"):
                keys[name] = values["key"]
            if values.get("known"):
                known[name] = facts(values["known"], f"known of {name}")
        else:
            raise SettingsError(f"{path.name}: [{section}] has to be [page] or [player name].")
        for k in values:
            if k not in allowed:
                raise SettingsError(f"{path.name}: \"{k}\" isn't a setting of [{section}].")
    if env["PLAYERS"]:   # this list replaces the file's
        players = [p.lower() for p in words(env["PLAYERS"])]
        keys, known = ({k: v for k, v in d.items() if k in players} for d in (keys, known))
    keys.update(pairs(env["KEYS"], "JOURNEY_KEYS"))
    for part in filter(str.strip, env["KNOWN"].split(";")):
        name, _, raw = part.partition(":")
        known[name.strip().lower()] = facts(raw, "JOURNEY_KNOWN")
    get = lambda variable, name, default="": env[variable] or page.get(name, "").strip() or default
    data = Path(get("DATA_DIR", "data", str(HERE / "data"))).expanduser()
    if not env["DATA_DIR"] and not data.is_absolute():
        data = path.parent / data   # in the file, it's seen from where the file is
    return Settings(players or ["me"], keys, known, get("TIMEZONE", "timezone"), get("LISTEN", "listen", "127.0.0.1"),
                    get("PORT", "port", "5087"), words(get("HOSTS", "hosts")), data)
