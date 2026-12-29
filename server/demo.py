"""Made-up notes, to look at the page before you have your own: python3 journey.py demo"""
import random

KNOWN = {"faction": "Exile"}
WHO = "Tilly Copperwhisk | Aurin | Engineer | Demo | level {}"
DAYS = [   # days ago, start level, places, tough foes, quests
    (6, 3, ["Buttonwood Grove", "Copper Hollow"], [], ["Lost and Found", "A Bucket of Bolts", "The Humming Tree"]),
    (4, 4, ["Glimmer Lake"], ["Old Snagglebark"], ["Three Wet Boots", "Mind the Mushrooms", "Pickles for the Captain", "Who Ate the Map?"]),
    (2, 5, ["Rustwater Outpost", "Whistling Caves"], ["Foreman Grindle"], ["Night Shift", "Borrowed Rockets", "Down the Wrong Pipe"]),
    (1, 6, ["Skyhook Landing"], ["Duchess Moth"], ["Tea with Robots", "One Last Lamp", "Up, Up and Away"]),
]
SMALL = ["Mossback Snail", "Copper Beetle", "Puffling", "Grumpy Turnip", "Lamp Moth", "Puddle Crab", "Tin Rat", "Fog Bat"]


def notes(now):
    """[(time, kind, text)], as the add-on would have written them, up to yesterday."""
    r, out = random.Random(7), []
    for i, (ago, level, places, tough, quests) in enumerate(DAYS):
        t = now - ago * 86400

        def note(kind, text, wait=90):
            nonlocal t
            t += r.randrange(wait // 2, wait * 2)
            out.append((t, kind, text))

        def fight(name, rank, health):
            note("foe", f"{name} id {r.randrange(1000, 9999)} type NonPlayer rank {rank} level {level} health {health}", 200)
            note("kill", f"{name} by Tilly Copperwhisk", 40)

        note("load", "0.3.0")
        note("who", WHO.format(level), 4)
        for n, place in enumerate(places):
            note("zone", f"{10 * i + n} {place}")
            for name in SMALL[2 * i:2 * i + 2] * 2:
                fight(name, 1, 400)
            for quest in quests[n::len(places)]:
                note("quest", quest, 500)
        if i == 1:
            note("death", "Tilly Copperwhisk (me)")
            note("challenge", "Turnip Toss")
        for name in tough:
            fight(name, 5, 4000 + 2600 * i)
        if i == 2:
            note("achievement", "Seen It, Mapped It")
            note("path-level", "2")
        note("level", str(level + 1))
        note("save", str(level + 1), 300)
    for text in ("achievement|2024-03-02|Welcome to Nexus", "achievement|2024-02-27|First Steps", "quest|The Ark|Wake Up Call",
                 "quest|The Ark|Mind the Gap", "quest||A Parcel for Pell", "title||Greenhorn", "lore||A Scorched Datacube"):
        out.append((out[-1][0], "past", text))   # "Before Journey" at the bottom
    return out
