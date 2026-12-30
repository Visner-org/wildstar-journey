# WildStar Journey

Your WildStar character's story, as a web page: levels, new places, quests, tough foes and knockouts. It fills itself
in while you play.

![The page of a made-up character](docs/screenshot.jpg)

See real ones with **Random journey** at <https://journeys.visner.org>.

## Two ways to use it

| | Only the add-on | Add-on + uploader |
|---|---|---|
| How notes get to your page | You copy and paste them: `/journey copy` in the game, then **Add notes** on the page | By themselves, a few minutes after you log out or type `/reloadui` |
| Extra program | None | A small one that runs in the background |
| Good for | Trying it out, a Mac, or if you'd rather not run a program | Not having to think about it |

You can switch at any time, or use both: notes that are there already aren't added twice.

The parts:

- **Journey**, an add-on that writes down what happens in the game.
- **The uploader** (optional), a small program that sends those notes to your page.
- **The page**, hosted for you at [journeys.visner.org](https://journeys.visner.org) or run by yourself.

## 1. Choose where the page lives

- **Hosted for you.** The easiest: [make a page](https://journeys.visner.org/new), free. Pick a name and save the password you get.
  Everyone with the address can see the page, without times of day, bookmarks or other players' names. You can delete it any time.
- **Your own PC.** Only you can see it. You need [Python](https://www.python.org/downloads/) 3.9 or newer.
  Download this project, open a terminal in its `server` folder and run:

  ```
  python3 journey.py
  ```

  On Windows it's `py journey.py`. Leave it running while you want to see or fill the page, and open
  <http://localhost:5087>. To see it with a made-up character first, run `python3 journey.py demo`.
- **Your own server.** So you can open it from other places or share it: see [server/README.md](server/README.md).

## 2. Install the add-on

If you'll use the uploader, skip this: its setup installs the add-on for you. If it can't find WildStar, it asks you
for the folder. To update the add-on later, open the newest uploader and choose **Change the settings**. By hand:

1. Download `Journey-addon.zip` from the [releases page](https://github.com/Visner-org/wildstar-journey/releases), and unpack its `Journey` folder into the game's `Addons` folder, so you get `Addons\Journey\toc.xml`.
   - Windows: `%APPDATA%\NCSOFT\WildStar\Addons` (paste that in Explorer's address bar; make the folder if it isn't there).
   - Mac and Linux: the same folder inside the Wine prefix or bottle the game runs in, under
     `drive_c/users/<name>/AppData/Roaming/NCSOFT/WildStar/Addons`.
2. If the game is open, type `/reloadui`. Otherwise, start it. A few seconds later, the chat says "Journey: on".

For a button on your bar: open the game menu (bottom left) and pin **Journey**.

![Journey in the game menu, with its pin](docs/menu-button.png)

The add-on was called Fight Notes before 0.4.0. If you put it in by hand: copy your notes first, then delete the
`FightNotes` folder. The uploader does this for you.

## 3. Get your notes onto the page

### Only the add-on: copy and paste

1. In the game, type `/journey copy` and press **Copy my notes**. No `/reloadui` needed: it has everything up to that second.
2. Paste it on your page: at [journeys.visner.org/manage](https://journeys.visner.org/manage) if it's hosted for you, or with
   **Add notes** at the bottom of a page you run yourself.

### Add-on + uploader: automatic

Get it from the [releases page](https://github.com/Visner-org/wildstar-journey/releases): one download each for Windows, Mac and
Linux. Double-click the program (Mac and Linux: unpack it first). It isn't signed, so Windows and Mac warn about an
unknown maker: on Windows click **More info**, then **Run anyway**; on a Mac, allow it under System Settings,
Privacy & Security. The Mac one hasn't been tried on a real Mac yet: please say if it works.

It asks where your page is:

- **On journeys.visner.org:** it needs your page's name and its password. You got the password when you made the page.
- **On your own server:** it needs the page's address (`http://localhost:5087` if it's on this PC), your player name (`me`,
  unless you changed it), and the password if you set one.

It checks them right away, puts the add-on in the game, and says what to do next.

## Good to know

- **The game saves notes only when you log out or type `/reloadui`.** Until then the uploader has nothing new to send
  (`/journey copy` always has everything). If the game crashes,
  the notes since the last save are lost.
- **Before Journey:** what your character did before the add-on (achievements with their day, quests, titles and lore)
  is picked up once, by itself, and listed at the bottom of the page. Kills and knockouts only count from when the
  add-on is installed. `/journey past` reads it again.
- **Gear and builds are your choice:** `/journey share` has tick boxes for your gear and your abilities and AMPs on your
  journey page, and for your build in the anonymous class list at https://journeys.visner.org/builds. Nothing about them
  is collected unless you tick it. The uploader or the game's file sends them, not "Copy my notes". For now only
  journeys.visner.org shows them, not a page you host yourself.
- `/journey` in the chat shows how many notes there are. `/journey mark` adds a bookmark to your page.
- The add-on doesn't write down other players' names.
- Anyone who can open your page can read it, including when you played.
- Fan servers don't always send every event, so some moments may be missing.

## About

A fan project, not connected to or approved by NCSOFT. WildStar and its names belong to NCSOFT. All drawings on the page were
made for this project; nothing comes from the game's files.

Made by Visner-org. Free software under the [GPL-3.0 or later](LICENSE), without any warranty. The two fonts have
their own licence: see [licenses](licenses/README.md).
