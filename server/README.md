# The page, on your own server

It needs only Python 3.9 or newer, nothing else to install. Notes are kept in one file, `journey.db`: back that up.

## With Python

1. Make a password: `python3 journey.py newkey`
2. Copy `journey.ini.example` to `journey.ini`. Put the password after `key =`, and change `listen` to `0.0.0.0`.
3. Run `python3 journey.py`. In the uploader, choose "On your own server" and give it the server's address, the player name
   and the password.

## With Docker

In this folder:

1. Copy `.env.example` to `.env` and fill in a player and a password (`JOURNEY_KEYS`). To make one without Python on the server:
   `docker run --rm python:3.13-alpine python -c "import secrets; print(secrets.token_urlsafe(24))"`
2. `docker compose up -d`

It listens on the server itself only, at port 5087. For your home network, take `127.0.0.1:` out of `compose.yml`.
The notes are in the volume `journey-data`.

## Opening it to the internet

- Put it behind something that does HTTPS, like Caddy, nginx or a tunnel. Over plain `http://` others on the way can read the password.
- Add the page's name to `hosts`, or it answers "This page isn't open under this name".
- The password is for sending notes. **Reading needs no password**: anyone with the address sees the page. To keep it private, use a
  VPN or add a login in front of it.

## Settings

In `journey.ini`, or as variables, which win:

| `journey.ini` | Variable | What | If empty |
|---|---|---|---|
| `[player name]` | `JOURNEY_PLAYERS` | Who may have notes: `ada, bob`. The first is at `/`, the others at `/?player=bob` | `me` |
| `key` | `JOURNEY_KEYS` | A password per player, 16 characters or more: `ada=..., bob=...` | none |
| `known` | `JOURNEY_KNOWN` | What the notes don't say, like the faction: `ada: faction=Exile, race=Aurin; bob: faction=Dominion` | none |
| `timezone` | `JOURNEY_TIMEZONE` | Like `Europe/Berlin`. On Windows this needs `pip install tzdata` | the computer's clock |
| `listen` | `JOURNEY_LISTEN` | `127.0.0.1` for this computer only, `0.0.0.0` for others too | `127.0.0.1` (Docker: `0.0.0.0`) |
| `port` | `JOURNEY_PORT` | | `5087` |
| `hosts` | `JOURNEY_HOSTS` | Names the page may be opened under: `journey.example.org`, or `.example.org` for every name under it | localhost and IP addresses |
| `data` | `JOURNEY_DATA_DIR` | The folder for the notes | `data` next to the program |
| | `JOURNEY_CONFIG` | Another place for `journey.ini` | next to the program |

With Docker, `JOURNEY_PORT` in `.env` is the port on the server.

It won't start with `listen` open to other computers, or with a name in `hosts`, until every player has a password.

## Tests

From the project's main folder:

```
python3 -m unittest discover -s server/tests
luajit addon/tests/test_fight_notes.lua
```
