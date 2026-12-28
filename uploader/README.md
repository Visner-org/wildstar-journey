# Journey uploader

One small Go program (standard library only) for Windows, macOS and Linux. It installs the Fight Notes
add-on, and sends the notes the game saved to a Journey page. What users read is in `docs/`.

- Build everything: `./build.sh` (needs Go, zip). Copies `../addon/FightNotes` to `addon/`, runs the tests, fills `dist/`.
- Tests: `go test .`, then `testing/e2e.py linux` and `testing/e2e.py wine` on what's in `dist/`. They use temp
  folders, a fresh Wine prefix and a pretend page on this computer.
- Other players stay out: their `foe` and `death` lines aren't sent; in a `kill` line, a killer who isn't
  one of your own characters is sent as `?`, and a victim that wasn't seen as a creature isn't sent.
- The setup knows two places: the hosted site (name and password) and your own server (address, player, password). What the
  hosted site's refusals mean is in `site.go`. `JOURNEY_UPLOADER_SITE` points it at another copy of the site, for tests.
- In `settings.json` the password is called `key`. It's never shown again or written in the log.
- The version is in `main.go`.
- Its own files: `%APPDATA%\journey-uploader`, `~/Library/Application Support/journey-uploader`, `~/.config/journey-uploader`.
- Starts with the computer through HKCU `Run` (Windows), a LaunchAgent (macOS), a systemd user unit (Linux).
- The Windows build has no console of its own, so the background copy shows nothing; it opens one when it asks something.

GPL-3.0. WildStar is a trademark of its owner; not affiliated.
