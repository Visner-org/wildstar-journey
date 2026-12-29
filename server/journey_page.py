"""How the Journey page looks (journey.py is the program). A loud cartoon space look: thick dark
outlines, slanted chunky letters, and glowing teal panels in the mood of WildStar's own windows.

One dark look on purpose, whatever the device's theme is: the page is a night sky.
Every drawing here is our own SVG, made for this page: nothing comes from the game or from other sites, and
the page loads nothing from outside. Text from the game goes through escape() on its way in.
"""
import base64
import hashlib
import random
import re
from datetime import datetime
from html import escape
from urllib.parse import quote

import journey_fonts

INK = "#160a30"
LINES = f'stroke="{INK}" stroke-linejoin="round" stroke-linecap="round"'

# --- Drawings: the medals ---------------------------------------------------------------------
# 64x64, one per kind of row. Flat colors with one shade and one highlight, and a thick outline.

BURST = "M32 2l6 9 10-5 1 11 11 1-5 10 9 6-9 6 5 10-11 1-1 11-10-5-6 7-6-7-10 5-1-11-11-1 5-10-9-6 9-6-5-10 11-1 1-11 10 5z"
MEDALS = {
    "level": f'''<path fill="#ff8a1f" d="{BURST}"/>
      <circle cx="32" cy="33" r="18" fill="#ffd93b"/><path d="M19 42a17 17 0 0 0 27 2 20 20 0 0 1-27-2z" fill="#ffb21f" stroke="none"/>
      <path fill="#fff" d="M32 19l12 12h-6v12H26V31h-6z"/>''',
    "path": '''<path fill="#5fd14a" d="M32 3l25 14v30L32 61 7 47V17z"/><path fill="#3da33a" stroke="none" d="M55 25v21L32 59 13 48c20 2 34-7 42-23z"/>
      <circle cx="32" cy="32" r="17" fill="#fff6dd"/><path fill="#ff4f7b" d="M41 20L36 36l-8-8z"/><path fill="#2ec7e6" d="M23 44l5-16 8 8z"/>''',
    "zone": '''<circle cx="31" cy="35" r="23" fill="#17c9c0"/><path fill="#0e94a6" stroke="none" d="M52 32a21 21 0 0 1-39 13c15 6 31 1 39-13z"/>
      <path fill="#8df06a" d="M12 30c5-1 8 2 13 0s2-8 8-9 3-6-2-7c-10 0-18 7-19 16z"/><path fill="#8df06a" stroke-width="3" d="M31 47c4-4 9-1 11-5s7-3 9-2c-3 8-9 14-17 16-4-2-6-6-3-9z"/>
      <path d="M40 37V6"/><path fill="#ff8a1f" d="M40 6c7-4 11 4 20 0v14c-9 4-13-4-20 0z"/>''',
    "kill": '''<path fill="#ff4f9a" d="M32 2l7 8 11-3 2 11 10 5-5 9 5 10-10 5-2 11-11-3-7 7-7-7-11 3-2-11-10-5 5-10-5-9 10-5 2-11 11 3z"/>
      <path fill="#8a93c9" d="M15 24l7-7h20l7 7v14l-6 5v7H21v-7l-6-5z"/><path fill="#646ca8" stroke="none" d="M47 26v11l-6 5v6H29c10-3 16-11 18-22z"/>
      <path fill="#ffe14d" d="M20 26l10 4c0 5-8 6-10-4z"/><path d="M37 26l8 7m0-7l-8 7"/><path d="M27 44v5m5-5v5m5-5v5" stroke-width="3.5"/><path d="M32 17v-5"/><circle cx="32" cy="9" r="3.5" fill="#ff3b3b"/>''',
    "creature": '''<path d="M23 20C20 12 16 9 11 9M41 20c3-8 7-11 12-11"/><circle cx="11" cy="9" r="4" fill="#ffd93b"/><circle cx="53" cy="9" r="4" fill="#ffd93b"/>
      <path fill="#8df06a" d="M8 52c-3-22 6-36 24-36s27 14 24 36c-4 5-8 5-12 0-4 6-8 6-12 0-4 6-8 6-12 0-4 5-8 5-12 0z"/><path fill="#4eb13d" stroke="none" d="M54 51c-3 4-6 4-10-2-4 6-8 6-12 0-4 6-8 6-12 0-3 4-6 5-9 2 20 2 36-6 40-23 4 6 4 14 3 23z"/>
      <circle cx="32" cy="32" r="10" fill="#fff"/><circle cx="34" cy="33" r="3.5" fill="#160a30"/>''',
    "foes": '''<circle cx="32" cy="32" r="22" fill="#ff8a1f"/><circle cx="32" cy="32" r="12" fill="#fff6dd"/><path d="M32 3v14m0 30v14M3 32h14m30 0h14"/><circle cx="32" cy="32" r="4" fill="#ff3b5b"/>''',
    "death": '''<circle cx="32" cy="32" r="28" fill="#6d5bd0"/><path fill="#4b3aa8" stroke="none" d="M57 36a26 26 0 0 1-49 5c18 8 38 6 49-5z"/>
      <path fill="#f4efff" d="M16 53V29c0-9 7-16 16-16s16 7 16 16v24l-6-5-5 5-5-5-5 5-5-5z"/><path fill="none" d="M23 26l6 6m0-6l-6 6M36 26l6 6m0-6l-6 6"/><ellipse cx="32" cy="40" rx="4" ry="4.5" fill="#160a30" stroke="none"/>''',
    "quest": '''<path fill="#7b4dff" d="M12 5h32l12 12v36l-6 6H14l-8-8V11z"/><path fill="#5a2fd6" stroke="none" d="M54 30v22l-5 5H15l-5-5c20 2 36-5 44-22z"/>
      <path fill="#7ff5ff" d="M16 15h24l7 7v26H16z"/><path fill="none" stroke="#1b9fb8" stroke-width="3.5" d="M22 23h12"/><path fill="none" stroke-width="12" d="M23 35l8 8 18-20"/><path fill="none" stroke="#ffd93b" stroke-width="6" d="M23 35l8 8 18-20"/>''',
    "achievement": '''<circle cx="32" cy="32" r="28" fill="#ff7a2f"/><path fill="#d9541b" stroke="none" d="M57 36a26 26 0 0 1-49 5c18 8 38 6 49-5z"/>
      <path fill="none" stroke-width="10" d="M20 19h-7c0 9 3 13 10 14M44 19h7c0 9-3 13-10 14"/><path fill="none" stroke="#ffd93b" stroke-width="4" d="M20 19h-7c0 9 3 13 10 14M44 19h7c0 9-3 13-10 14"/>
      <path fill="#ffd93b" d="M19 12h26v14c0 9-6 14-13 14s-13-5-13-14z"/><path fill="#ffb21f" stroke="none" d="M43 14v12c0 7-4 11-10 12 4-6 6-14 5-24z"/><path fill="#ffd93b" d="M28 40h8v6h6v7H22v-7h6z"/><path fill="#fff" stroke="none" d="M23 16h4v11c-3-2-4-5-4-11z"/>''',
    "challenge": '''<path fill="#ffd93b" d="M26 3h12v8H26z"/><path fill="#ffd93b" d="M47 12l6 6-5 5-6-6z"/><circle cx="32" cy="36" r="24" fill="#2ec7e6"/><path fill="#1791c4" stroke="none" d="M54 38a22 22 0 0 1-41 9c16 5 32 1 41-9z"/>
      <circle cx="32" cy="36" r="16" fill="#fff6dd"/><path fill="#ff8a1f" d="M35 22L23 38h8l-3 12 13-17h-8z"/>''',
    "title": '''<path fill="#ff5fb0" d="M32 3l29 29-29 29L3 32z"/><path fill="#d1358a" stroke="none" d="M58 32L32 58 9 35c18 7 36 6 49-3z"/>
      <path fill="#ffd93b" d="M14 23l9 7 9-13 9 13 9-7-4 22H18z"/><path fill="#ffb21f" stroke="none" d="M47 28l-3 15H28c8-1 15-6 19-15z"/><circle cx="32" cy="37" r="3.5" fill="#2ec7e6" stroke-width="3"/>''',
    "mark": '''<circle cx="32" cy="32" r="28" fill="#14b8a6"/><path fill="#0d8a86" stroke="none" d="M57 36a26 26 0 0 1-49 5c18 8 38 6 49-5z"/>
      <path fill="#ff4f7b" d="M18 10h28v44L32 43 18 54z"/><path fill="#fff" stroke-width="3" d="M32 16l3.5 7 7.5 1-5.5 5 1.5 8-7-4-7 4 1.5-8-5.5-5 7.5-1z"/>''',
}
SYMBOLS = ('<svg width="0" height="0" style="position:absolute" aria-hidden="true"><defs>' + "".join(
    f'<symbol id="m-{k}" viewBox="-1 -1 66 66"><g {LINES} stroke-width="4">{v}</g></symbol>' for k, v in MEDALS.items()) + "</defs></svg>")

# --- Drawings: the sky ------------------------------------------------------------------------

STAR = "M0-10C1-3 3-1 10 0 3 1 1 3 0 10-1 3-3 1-10 0-3-1-1-3 0-10z"


def sky():
    """The page's backdrop: clouds of space gas in flat cartoon shapes, stars and two far-off worlds. The ground at
    the bottom has the page's own color, so the picture has no hard edge where a tall page goes on below it."""
    r = random.Random(11)
    dots = "".join(f'<circle cx="{r.randrange(1600)}" cy="{r.randrange(1000)}" r="{r.choice((1, 1.4, 2, 2.6))}"/>' for _ in range(120))
    stars = "".join(f'<path class="tw t{i % 3}" d="{STAR}" transform="translate({r.randrange(40, 1560)} {r.randrange(30, 960)}) '
                    f'scale({r.choice((.6, .8, 1.1, 1.5))})"/>' for i in range(24))
    return f'''<svg class="sky" viewBox="0 0 1600 1000" preserveAspectRatio="xMidYMax slice" aria-hidden="true">
<defs><linearGradient id="space" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#1c0c52"/><stop offset=".45" stop-color="#34137d"/><stop offset="1" stop-color="#0c4a7c"/></linearGradient></defs>
<path fill="url(#space)" d="M0 0h1600v1000H0z"/>
<path fill="#4a1c9c" d="M0 250c90-60 160 20 240-30s60-130 190-120 120 90 220 60 150-120 280-90 90 110 200 100 130-100 250-90 130 60 220 20v330c-120 60-190-40-300 0s-140 100-270 70-130-90-250-60-150 110-290 80-140-110-260-70S90 500 0 430z"/>
<path fill="#6324b5" d="M0 300c80-40 150 30 230-10s90-100 190-90 130 80 230 50 160-90 270-70 110 90 210 80 130-80 240-70 140 50 230 20v150c-120 50-190-30-290 0s-150 80-270 60-140-80-260-50-150 90-280 60-150-90-260-60S80 440 0 390z" opacity=".75"/>
<path fill="#0f6c97" d="M0 760c120-70 210 20 330-20s130-90 270-70 150 80 290 50 190-100 330-70 170 70 380 10v340H0z" opacity=".7"/>
<path fill="#1590a8" d="M0 860c140-50 240 20 370-10s150-60 280-40 180 60 320 30 200-60 320-40 180 40 310 10v190H0z" opacity=".55"/>
<g fill="#e9dcff" opacity=".8">{dots}</g><g fill="#fff3b0">{stars}</g>
<g stroke="{INK}" stroke-width="6"><circle cx="180" cy="690" r="46" fill="#ff7a5c"/><path d="M221 690a42 42 0 0 1-78 20c30 12 62 5 78-20z" fill="#cc4668" stroke="none"/><circle cx="168" cy="676" r="8" fill="#e85d5d" stroke-width="4"/>
<circle cx="1455" cy="600" r="34" fill="#5fe0c8"/><path d="M1486 600a31 31 0 0 1-58 14c22 9 46 4 58-14z" fill="#2ba7ab" stroke="none"/>
<path fill="#1c0c52" d="M-20 1020V952c60-26 110-22 170-2 50-34 120-40 180-6 60-20 90-14 140 4 70-44 160-46 230-4 60-22 110-20 160 0 60-36 140-40 200-4 60-24 110-18 160 2 60-34 130-36 190-4 80-24 140-20 230 10v72z"/></g></svg>'''


PLANET = f'''<svg class="planet" viewBox="0 0 460 380" aria-hidden="true"><g {LINES} stroke-width="9">
<g transform="rotate(-16 230 190)"><path fill="#37d8d0" d="M20 190c0-34 94-62 210-62s210 28 210 62h-46c0-18-74-32-164-32S66 172 66 190z"/></g>
<circle cx="230" cy="190" r="132" fill="#ff9a2e"/>
<g stroke="none"><path fill="#ffc04a" d="M112 146c40-52 128-88 206-60-20-18-52-28-88-28-56 0-102 36-118 88z"/><path fill="#ffb03a" d="M104 172c50-40 150-72 236-52l10 24c-80-22-180 6-248 62z"/><path fill="#f0702a" d="M103 214c70-46 170-60 254-36v24c-90-18-180 0-246 50z"/>
<path fill="#d94a3a" d="M356 176c14 80-52 144-126 144-54 0-94-26-114-68 90 38 192 12 240-76z"/><ellipse cx="172" cy="112" rx="30" ry="12" fill="#ffe39a" transform="rotate(-32 172 112)"/></g>
<circle cx="286" cy="118" r="17" fill="#f0702a" stroke-width="6"/><circle cx="196" cy="266" r="13" fill="#b93545" stroke-width="6"/><circle cx="318" cy="150" r="7" fill="#f0702a" stroke-width="5"/>
<g transform="rotate(-16 230 190)"><path fill="#2ee6dc" d="M20 190h46c0 18 74 32 164 32s164-14 164-32h46c0 34-94 62-210 62S20 224 20 190z"/><path fill="none" stroke="#b6fff6" stroke-width="6" d="M46 205c30 20 92 32 160 34"/><path fill="none" stroke="#1295a8" stroke-width="7" d="M300 232c46-6 86-18 108-32"/></g></g></svg>'''

SHIP = f'''<svg class="ship" viewBox="0 0 300 170" aria-hidden="true"><g {LINES} stroke-width="7">
<g class="flame"><path fill="#ff5a2f" d="M76 74C48 62 34 70 6 62c12 12 6 16-4 24 14 0 12 8 4 20 28-4 42 4 70-10z"/><path fill="#ffd93b" stroke="none" d="M74 78c-18-4-30 0-44-4 6 8 6 12 0 18 16-2 28 2 44-4z"/></g>
<path fill="#e23f7c" d="M118 58L88 12l58 12 34 32z"/><path fill="#c2dbe8" d="M70 60l18-6v66l-18-6z"/>
<path fill="#ffb52e" d="M86 60c40-22 130-28 186 26-50 58-150 56-186 34z"/><path fill="#f07f1f" stroke="none" d="M90 104c60 14 130 6 176-18-46 48-138 50-176 30z"/>
<path fill="none" stroke="#fff0b8" stroke-width="6" d="M104 64c14-6 30-9 46-10"/>
<path fill="#7ff5ff" d="M164 52c8-34 66-30 78 8-22-6-56-8-78-8z"/><path fill="#fff" stroke="none" d="M178 44c5-10 16-14 26-13-9 4-14 8-17 14z"/>
<circle cx="140" cy="88" r="12" fill="#7ff5ff"/><path fill="#e23f7c" d="M112 116l-30 42 74-12 26-26z"/><path fill="none" stroke-width="5" d="M206 74c6 10 6 24 0 34M234 78c4 6 4 14 0 20"/><path fill="#fff6dd" d="M262 78c8 2 14 8 26 8-12 2-18 8-26 9z" stroke-width="6"/></g></svg>'''


def rock(cls, top="#7be04b", shade="#4eb13d", crystal="#7ff5ff"):
    """A floating rock with a meadow and two crystals on it."""
    return f'''<svg class="rock {cls}" viewBox="0 0 200 180" aria-hidden="true"><g {LINES} stroke-width="7">
<path fill="{crystal}" d="M118 62l8-44 16-12 12 18-4 40z"/><path fill="#fff" stroke="none" opacity=".7" d="M130 58l6-38 6-5-2 42z"/><path fill="{crystal}" d="M100 62l-10-24 14-10 14 34z"/>
<path fill="#8c5bb8" d="M14 74l172-4-22 38-26 12-14 38-22 14-18-30-28-8-14-32z"/><path fill="#653a94" stroke="none" d="M178 76l-18 28-26 12-12 38-18 12-6-14c28-14 40-50 80-76z"/><path fill="none" stroke-width="5" d="M56 100l14 12M96 122l8 14"/>
<path fill="{top}" d="M10 74c2-18 28-22 42-18 12-10 36-10 48-2 20-8 44-4 54 4 16-2 36 4 36 14-6 12-18 6-24 14-8 8-18-2-26 4-10 10-22 0-32 2s-16 10-28 2-24 4-34-4-34 2-36-16z"/><path fill="{shade}" stroke="none" d="M20 80c40 4 110-2 164-8-4 8-14 6-20 12-8 8-18-2-26 4-10 10-22 0-32 2s-16 10-28 2-24 4-34-4c-8-2-18 0-24-8z"/></g></svg>'''


LOGO = f'''<svg class="logo" viewBox="0 0 640 214" role="img" aria-label="Journey">
<defs><linearGradient id="gold" x1="0" y1="0" x2="0" y2="1"><stop offset=".12" stop-color="#fff7a8"/><stop offset=".5" stop-color="#ffd22e"/><stop offset=".52" stop-color="#ff9d1c"/><stop offset=".9" stop-color="#ff5f2e"/></linearGradient></defs>
<g transform="rotate(-5 320 107) skewX(-10)"><path d="M34 158h584l26 16-26 22H52L22 178z" fill="#12b9c4" stroke="{INK}" stroke-width="9" stroke-linejoin="round"/>
<path d="M50 166h560" stroke="#8ff9f3" stroke-width="5" stroke-linecap="round"/>
<g font-family="Journey Display" font-size="162" text-anchor="middle" stroke-linejoin="round">
<g fill="{INK}" stroke="{INK}"><text x="346" y="155" textLength="560" stroke-width="30">JOURNEY</text><text x="346" y="146" textLength="560" stroke-width="30">JOURNEY</text></g>
<text x="346" y="150" textLength="560" fill="#7b2ff0" stroke="#7b2ff0" stroke-width="13">JOURNEY</text>
<text x="346" y="140" textLength="560" fill="none" stroke="{INK}" stroke-width="13">JOURNEY</text>
<text x="346" y="140" textLength="560" fill="url(#gold)">JOURNEY</text></g></g>
<path d="{STAR}" transform="translate(66 34) scale(3.1)" fill="#fff" stroke="{INK}" stroke-width="2.2"/><path d="{STAR}" transform="translate(596 28) scale(1.9)" fill="#7ff5ff" stroke="{INK}" stroke-width="3"/></svg>'''


def explorer(long_ears):
    """The portrait: a space explorer behind a visor, so it stands for anyone. Long ears for an Aurin."""
    ear = '''<path fill="#ffb27a" d="M66 92C40 74 20 40 22 8c30 8 58 34 68 66z"/><path fill="#ff7f8f" stroke-width="5" d="M66 78C50 64 38 44 36 26c16 8 32 26 40 46z"/>'''
    top = f'<g>{ear}</g><g transform="matrix(-1 0 0 1 240 0)">{ear}</g>' if long_ears else \
        '<path d="M120 60V26"/><circle cx="120" cy="22" r="9" fill="#ff4f7b"/>'
    return f'''<svg class="face" viewBox="0 0 240 240" aria-hidden="true"><g {LINES} stroke-width="8">{top}
<path fill="#ff8a1f" d="M34 240c4-40 40-54 86-54s82 14 86 54z"/><path fill="#d95d1c" stroke="none" d="M202 238c-4-26-20-38-44-44 8 14 6 30-6 44z"/><path fill="#fff6dd" d="M70 190c30 18 70 18 100 0l8 14c-34 22-82 22-116 0z"/>
<path fill="#f2f0ff" d="M42 130c0-46 34-78 78-78s78 32 78 78-34 70-78 70-78-24-78-70z"/><path fill="#b7a8ea" stroke="none" d="M194 126c2 46-34 70-74 70-22 0-42-7-56-20 52 14 108 0 130-50z"/>
<path fill="#103a6b" d="M58 134c0-32 26-46 62-46s62 14 62 46-26 44-62 44-62-12-62-44z"/><path fill="#1a63a0" stroke="none" d="M64 128c2-24 26-34 56-34 20 0 36 4 46 14-40-4-74 8-94 40-5-5-8-12-8-20z"/>
<g class="eyes" stroke="none" fill="#7ff5ff"><path d="M82 128c0-10 5-16 11-16s11 6 11 16-5 18-11 18-11-8-11-18zM136 128c0-10 5-16 11-16s11 6 11 16-5 18-11 18-11-8-11-18z"/></g><path d="M110 156c6 6 14 6 20 0" fill="none" stroke="#7ff5ff" stroke-width="5"/>
<circle cx="46" cy="138" r="14" fill="#2ee6dc"/><circle cx="194" cy="138" r="14" fill="#2ee6dc"/><path fill="none" stroke="#fff" stroke-width="7" d="M74 82c8-8 18-12 28-14"/></g></svg>'''


CHIPS = {   # little signs in front of race, class, faction and realm
    "race": '<circle cx="16" cy="9" r="7" fill="#fff6dd"/><path fill="#fff6dd" d="M3 31c0-9 5-14 13-14s13 5 13 14z"/>',
    "class": '<path fill="#fff" d="M4 28C2 18 6 8 14 3c-3 8-2 14 0 20zM17 29c-2-10 2-19 11-26-2 9-1 15 0 21z"/>',
    "faction": '<path fill="#ffe14d" d="M16 2l4 9 10 1-8 7 3 10-9-6-9 6 3-10-8-7 10-1z"/>',
    "realm": '<circle cx="16" cy="16" r="10" fill="#fff"/><path fill="none" d="M2 20c4 6 28-1 28-8"/>',
}

ICON_SVG = f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="14" fill="#7a35f0"/><g stroke="{INK}" stroke-width="3.5" stroke-linejoin="round"><g transform="rotate(-20 32 33)"><path fill="#2ee6dc" d="M2 33c0-7 13-11 30-11s30 4 30 11H51c0-3-8-5-19-5s-19 2-19 5z"/></g><circle cx="32" cy="33" r="19" fill="#ffb02e"/><path fill="#f0602c" stroke="none" d="M49 34A17.3 17.3 0 0 1 17 41c13 4 25 1 32-7z"/><g transform="rotate(-20 32 33)"><path fill="#2ee6dc" d="M2 33h11c0 3 8 5 19 5s19-2 19-5h11c0 7-13 11-30 11S2 40 2 33z"/></g></g></svg>'''
# ICON_SVG as a 180 px picture without round corners, for phones' home screens
ICON_PNG = "data:image/png;base64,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"

SKIES = [("#ff8f5c", "#ffd36b", "#c23f7a", "#7a2a86"), ("#36d3d6", "#bff7c4", "#1c8f95", "#17566f"), ("#7b5cff", "#ff9ad5", "#5130b8", "#311c80"),
         ("#2f9bff", "#a8f0ff", "#2e6fbe", "#1f3f86"), ("#ffb02e", "#fff0a0", "#d9682c", "#8f3454"), ("#e652a8", "#ffc3a0", "#93309a", "#4f1d78")]


def hash_of(s):
    return int(hashlib.sha256(s.lower().encode()).hexdigest()[:12], 16)


def postcard(name):
    """A small made-up view for a place, always the same one for the same name (not what the place looks like)."""
    r = random.Random(hash_of(name))
    top, low, far, near = r.choice(SKIES)

    def hills(y, wild):
        return f"M-10 130V{y}" + "".join(f"q{20 + r.randrange(16)} {-r.randrange(8, wild)} 56 {r.randrange(-7, 8)}" for _ in range(8)) + "V130z"

    x, y, size = r.randrange(60, 340), r.randrange(28, 42), r.randrange(14, 25)
    moon = f'<circle cx="{x}" cy="{y}" r="{size}" fill="#fff3c4"/>'
    if r.random() < .6:
        ring = f'cx="{x}" cy="{y}" rx="{size + 13}" ry="5" fill="none" transform="rotate(-14 {x} {y})"'
        moon += f'<ellipse {ring} stroke-width="8"/><ellipse {ring} stroke="#fff" stroke-width="3"/>'
    words = name.lower()   # what stands there follows the name where it gives a hint
    if any(w in words for w in ("forest", "wood", "grove", "glade", "garden", "farm")):
        kinds = ("tree", "mushroom")
    elif any(w in words for w in ("lab", "bay", "station", "dock", "city", "outpost", "camp", "landing", "observatory", "arkship")):
        kinds = ("tower", "crystal")
    else:
        kinds = r.sample(("mushroom", "crystal", "tree", "tower"), 2)
    cap = r.choice(("#ff4f7b", "#7b4dff", "#ffd93b", "#2ee6dc", "#8df06a"))
    shapes = {"mushroom": f'<path fill="#fff6dd" d="M-4 4l2-28h6l2 28z"/><path fill="{cap}" d="M-20-20C-16-44 18-44 22-20z"/><circle cx="-5" cy="-29" r="3" fill="#fff" stroke="none"/><circle cx="7" cy="-26" r="2.5" fill="#fff" stroke="none"/>',
              "crystal": f'<path fill="{cap}" d="M-12 4l-4-28 8-12 8 12V4zM2 4l4-40 9-10 7 14-6 36z"/>',
              "tree": f'<path fill="#8a4b2a" d="M-3 4l1-24h5l2 24z"/><circle cx="0" cy="-32" r="16" fill="{cap}"/><path d="M-9-36c2-5 5-7 9-7" fill="none" stroke="#fff" stroke-width="3"/>',
              "tower": f'<path fill="#c9d3ff" d="M-10 4l3-38H7l3 38z"/><path fill="{cap}" d="M-12-34L0-52l12 18z"/><path d="M0-22v6"/>'}
    plants = "".join(f'<g transform="translate({px} {r.randrange(98, 106)}) scale({r.choice((.7, .9, 1.2))})">{shapes[r.choice(kinds)]}</g>'
                     for px in sorted(r.sample(range(20, 390, 34), 5)))
    gid = f"p{hash_of(name) % 10**9}"
    return (f'<svg class="post" viewBox="0 0 400 112" preserveAspectRatio="xMidYMax slice" aria-hidden="true"><defs><linearGradient id="{gid}" x1="0" y1="0" x2="0" y2="1">'
            f'<stop offset="0" stop-color="{top}"/><stop offset="1" stop-color="{low}"/></linearGradient></defs><path fill="url(#{gid})" d="M0 0h400v112H0z"/>'
            f'<g {LINES} stroke-width="4.5">{moon}<path fill="{far}" d="{hills(84, 34)}"/>{plants}<path fill="{near}" d="{hills(102, 14)}"/></g></svg>')


WORLDS = [("#ff9a2e", "#d94a3a", "#ffd36b", "#2ee6dc"), ("#2ed3c6", "#1a7f9c", "#a6fbe0", "#ffd93b"), ("#a45cff", "#5a2bb8", "#dcb6ff", "#ff8a1f"),
          ("#ff5fa2", "#a92a86", "#ffc0d6", "#7ff5ff"), ("#7ed957", "#2f8f55", "#d4ff9e", "#ff5fb0"), ("#4aa3ff", "#2a50b8", "#bfe4ff", "#ffd93b")]


def world(level):
    """The planet beside a chapter's name: six sets of colors and three kinds, by level."""
    n = level or 0
    main, dark, light, ring = WORLDS[n % 6]
    marks = [f'<path fill="{light}" stroke="none" opacity=".75" d="M23 46c18-12 42-18 60-12l5 8c-22-6-46 0-66 14z"/>',
             f'<g fill="{dark}" stroke-width="3.5"><circle cx="46" cy="40" r="8"/><circle cx="69" cy="54" r="6"/><circle cx="42" cy="64" r="4"/></g>',
             f'<path fill="{light}" stroke-width="3.5" d="M22 50c10-4 14 6 24 2s0-14 12-16 6-10 0-14c-18-2-34 12-36 28zM60 88c0-10 10-8 14-16s10-6 14-6c-4 12-14 20-28 22z"/>'][n % 3]
    back = front = ""
    if n % 3 != 1:
        back = f'<g transform="rotate(-18 55 55)"><path fill="{ring}" d="M4 56c0-10 23-17 51-17s51 7 51 17H92c0-5-16-9-37-9s-37 4-37 9z"/></g>'
        front = f'<g transform="rotate(-18 55 55)"><path fill="{ring}" d="M4 56h14c0 5 16 9 37 9s37-4 37-9h14c0 10-23 17-51 17S4 66 4 56z"/></g>'
    return (f'<svg class="world" viewBox="0 0 110 110" aria-hidden="true"><g {LINES} stroke-width="5.5">{back}<circle cx="55" cy="55" r="35" fill="{main}"/>'
            f'<path fill="{dark}" stroke="none" d="M87 56a32 32 0 0 1-59 17c24 8 48 2 59-17z"/>{marks}{front}</g></svg>')


# --- The words --------------------------------------------------------------------------------

LABEL = {"level": "Level up!", "path": "Path level up", "zone": "New place", "kill": "Tough foe beaten", "creature": "New creature",
         "death": "Ouch", "quest": "Quest done", "achievement": "Achievement", "challenge": "Challenge done", "title": "New title", "mark": "Bookmark"}
FOLDED = {"quest": "quests done", "creature": "new creatures"}


def about(seconds):
    minutes = round(seconds / 60)
    if minutes < 1:
        return "under a minute"
    if minutes < 90:
        return f"about {minutes} min"
    hours = seconds / 3600
    return f"about {hours:.1f} hours".replace(".0 ", " ") if hours < 9.95 else f"about {round(hours):,} hours"


def day(t, tz, week=True):
    d = datetime.fromtimestamp(t, tz)
    year = f", {d.year}" if d.year != datetime.now(tz).year else ""
    return f"{d:%a} {d:%b} {d.day}{year}" if week else f"{d:%b} {d.day}{year}"


def clock(t, tz):
    d = datetime.fromtimestamp(t, tz)
    return f"{d.hour % 12 or 12}:{d:%M} {'AM' if d.hour < 12 else 'PM'}"


def moment(t, tz, week=True):
    return f"{day(t, tz, week)}, {clock(t, tz)}"


def span(a, b, tz):
    a, b = day(a, tz, False), day(b, tz, False)
    return a if a == b else f"{a} – {b}"


def panel(inner, cls=""):
    return f'<div class="panel {cls}"><div class="in">{inner}</div></div>'


def row_html(r, tz):
    if r["kind"] == "folded":
        kind, rows = r["of"], r["rows"]
        t, oldest = rows[0]["t"], rows[-1]
        key = f'{kind[0]}f{oldest["t"]}-{hash_of(oldest["title"]) % 9999}'   # the oldest one's: the row stays open when more join it
        items = "".join(f'<li><span>{escape(q["title"])}</span><time>{moment(q["t"], tz, False)}</time></li>' for q in rows)
        body = (f'<details data-k="{key}"><summary><span class="label">{len(rows)} {FOLDED[kind]}</span><strong>{escape(rows[0]["title"])}</strong>'
                f'<span class="sub">and {len(rows) - 1} more</span><span class="more"><i class="o">Show all</i><i class="c">Hide</i></span></summary><ul>{items}</ul></details>')
        cls = f"{kind} fold"
    else:
        kind, t = r["kind"], r["t"]
        key = f'{kind}{t}-{hash_of(r["title"]) % 99999}'
        art = postcard(r["title"]) if kind == "zone" else '<i class="rays"></i>' if kind == "level" else ""
        sub = f'<span class="sub">{escape(r["sub"])}</span>' if r["sub"] else ""
        body = f'{art}<div class="words"><span class="label">{LABEL[kind]}</span><strong>{escape(r["title"])}</strong>{sub}</div>'
        cls = kind
    return (f'<li class="row {cls}" data-r="{key}"><div class="when"><b>{day(t, tz)}</b><span>{clock(t, tz)}</span></div>'
            f'<svg class="medal" aria-hidden="true"><use href="#m-{kind}"/></svg>{panel(body)}</li>')


def past_day(text, tz, week=True):
    try:
        d = datetime.strptime(text, "%Y-%m-%d")
    except ValueError:
        return ""
    return day(d.replace(hour=12, tzinfo=tz).timestamp(), tz, week)


def many(n, word):
    return f'{n:,} {word}{"s" * (n != 1)}'


def story_key(name):
    """"The Lives and Deaths of Moodies" the quest story is "Lives and Deaths of Moodies" the episode."""
    return re.sub(r"^the ", "", name.strip().lower())


def before_row(cls, medal, when, label, title, sub="", items=(), key=""):
    words = f'<span class="label">{label}</span><strong>{escape(title)}</strong>' + (f'<span class="sub">{sub}</span>' if sub else "")
    if items:
        inside = "".join(f"<li><span>{escape(r['title'])}</span></li>" for r in items)
        body = (f'<details data-k="past-{hash_of(key)}"><summary>{words}<span class="more"><i class="o">Show all</i><i class="c">Hide</i></span></summary>'
                f'<ul>{inside}</ul></details>')
        cls += " fold"
    else:
        body = f'<div class="words">{words}</div>'
    return (f'<li class="row {cls}"><div class="when"><b>{when or "No date"}</b></div>'
            f'<svg class="medal" aria-hidden="true"><use href="#m-{medal}"/></svg>{panel(body)}</li>')


def before_html(b, tz):
    """What the game remembered from before the add-on, as the oldest part of the timeline. An achievement has its
    day. A finished story's quests go inside its "Episode Completion" one. The game gives no day for the rest."""
    if not b:
        return ""
    stories = {}
    for r in b.get("quest", []):
        stories.setdefault(r["extra"] or "Other", []).append(r)
    by_key = {story_key(k): k for k in stories}
    rows = ""
    for r in b.get("achievement", []):
        done = r["title"].removeprefix("Episode Completion: ")
        name = by_key.pop(story_key(done), None) if done != r["title"] else None
        quests = stories.pop(name) if name else []
        rows += before_row("achievement", "achievement", past_day(r["extra"], tz), "Achievement", r["title"],
                           many(len(quests), "quest") if quests else "", quests, f'a {r["title"]}')
    for name, quests in stories.items():
        rows += before_row("quest", "quest", "", "Quests done", name, many(len(quests), "quest"), quests, f"q {name}")
    for kind, medal, words in (("title", "title", "title"), ("lore", "zone", "lore find")):
        if found := b.get(kind):
            rows += before_row("title", medal, "", many(len(found), words), found[0]["title"],
                               f"and {len(found) - 1} more" if len(found) > 1 else "", found if len(found) > 1 else (), kind)
    dates = [r["extra"] for r in b.get("achievement", []) if past_day(r["extra"], tz)]
    facts = []
    if dates:
        first, last = past_day(min(dates), tz, False), past_day(max(dates), tz, False)
        facts.append(first if first == last else f"{first} – {last}")
    facts += [many(len(b[k]), k) for k in ("achievement", "quest") if b.get(k)]
    return (f'<section class="chapter"><header>{world(None)}<div><h2><span>Before Journey</span></h2><p>{" · ".join(facts)}</p></div></header>'
            f'<ol>{rows}</ol></section>')


def chapter_html(ch, tz, newest=False):
    quests = sum((len(r["rows"]) if r["of"] == "quest" else 0) if r["kind"] == "folded" else r["kind"] == "quest" for r in ch["rows"])
    facts = [span(ch["start"], ch["end"], tz), about(ch["played"])] + ([f'{quests} quest{"s" * (quests != 1)}'] if quests else [])
    name = f'Level {ch["level"]}' if ch["level"] else "First steps"
    if newest and ch["played"] < 600 and ch["rows"] and all(r["kind"] == "level" for r in ch["rows"]):
        facts = ["Just reached. The way here is below"]   # else it looks as if something is missing
    rows = "".join(row_html(r, tz) for r in ch["rows"])
    return (f'<section class="chapter"><header>{world(ch["level"])}<div><h2><span>{name}</span></h2><p>{" · ".join(facts)}</p></div></header>'
            + (f"<ol>{rows}</ol>" if rows else "") + "</section>")


TILES = [("quests", "Quests done", "quest"), ("foes", "Foes beaten", "foes"), ("tough", "Tough foes", "kill"),
         ("creatures", "Kinds of foe", "creature"), ("places", "Places found", "zone"), ("deaths", "Knockouts", "death")]


def story_html(s, player, others, tz):
    """Everything that changes as notes come in. others: [(character, link, showing now)] when there's more than one."""
    f = s["facts"]
    name = f.get("name") or player.capitalize()
    chips = "".join(f'<li class="{k}"><svg viewBox="-2 -2 36 36" aria-hidden="true"><g {LINES} stroke-width="3.5">{CHIPS[k]}</g></svg>'
                    f'<span><span class="vh">{k.capitalize()}: </span>{escape(f[k])}</span></li>' for k in ("race", "class", "faction", "realm") if f.get(k))
    info = [(k, v) for k, v in (("Now in", f.get("zone")), ("Time played", about(s["played"]) if s["last"] else ""),
                                ("Last note", moment(s["last"], tz) if s["last"] else "")) if v]
    level = (f'<div class="lv"><svg viewBox="-1 -1 66 66" aria-hidden="true"><g {LINES} stroke-width="3"><path fill="#ff8a1f" d="{BURST}"/>'
             f'<circle cx="32" cy="32" r="20" fill="#ffd93b"/></g></svg><span>Level</span><b>{f["level"]}</b></div>') if f.get("level") else ""
    tabs = ('<nav class="who" aria-label="Characters">' + "".join(f'<a href="{escape(link)}"{" aria-current=page" if on else ""}>{escape(n)}</a>' for n, link, on in others)
            + "</nav>") if others else ""
    empty = not s["chapters"]
    tiles = "" if empty else '<ul class="tiles">' + "".join(
        f'<li><svg aria-hidden="true"><use href="#m-{icon}"/></svg><div><b>{s["totals"][k]:,}</b><span>{label}</span></div></li>' for k, label, icon in TILES) + "</ul>"
    head = tabs + (f'<div class="frame"><i class="edge"></i><div class="top"><div class="portrait"><div class="hex">{explorer(str(f.get("race", "")).lower() == "aurin")}</div>{level}</div>'
                   f'<div class="id"><h1>{escape(name)}</h1><ul class="chips">{chips}</ul><dl>'
                   + "".join(f"<div><dt>{k}</dt><dd>{escape(v)}</dd></div>" for k, v in info) + f"</dl></div></div>{tiles}</div>")
    before = before_html(s.get("before"), tz)
    if empty:
        return head + (f'<div class="line">{before}</div>' if before else "") + panel(f'{rock("big")}<div><h2>The story starts soon</h2><p>Play a little. The first level, place or quest shows up here by itself.</p></div>', "empty")
    first = s["chapters"][0]["start"]
    began = moment(first, tz)
    old = min((r["extra"] for r in (s.get("before") or {}).get("achievement", []) if past_day(r["extra"], tz)), default="")
    if old and old < f"{datetime.fromtimestamp(first, tz):%Y-%m-%d}":   # the timeline now goes back further
        began = past_day(old, tz)
    return (head + '<div class="line">' + "".join(chapter_html(c, tz, newest=c is s["chapters"][-1]) for c in reversed(s["chapters"]))
            + before + f'</div><div class="start">{rock("big")}<p><b>The story starts here</b>{began}</p></div>')


# --- The page ---------------------------------------------------------------------------------

STYLE = """
@font-face{font-family:"Journey Display";src:url(data:font/woff2;base64,@DISPLAY@) format("woff2");font-display:block}
@font-face{font-family:"Journey Text";src:url(data:font/woff2;base64,@TEXT@) format("woff2");font-weight:600}
:root{color-scheme:dark;--ink:#160a30;--cream:#fff6dd;--aqua:#6ff7e6;--mint:#6df5a4;--lime:#dcf56b;--yellow:#ffd93b;
 --teal-face:radial-gradient(120% 90% at 50% 112%,#1fb39a 0,transparent 70%),linear-gradient(180deg,#0f5f66,#0c4654);
 --cut:polygon(18px 0,100% 0,100% calc(100% - 18px),calc(100% - 18px) 100%,0 100%,0 18px)}
*{box-sizing:border-box}
html{background:#1c0c52;overflow-x:hidden;scroll-behavior:smooth;-webkit-text-size-adjust:100%}
body{margin:0;color:var(--cream);font:600 17px/1.4 "Journey Text","Trebuchet MS",system-ui,sans-serif;overflow-x:clip;min-height:100vh}
h1,h2,p,ul,ol,dl,dd{margin:0;padding:0}ul,ol{list-style:none}a{color:inherit}
.vh{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}
.sky{position:fixed;inset:0;width:100%;height:100%;z-index:-2}
.wrap{max-width:1080px;margin:0 auto;padding:0 16px 40px;position:relative}
h1,h2,.panel strong,.tiles b,.lv b,.when b,.start b{font-family:"Journey Display","Arial Black",Impact,sans-serif;font-weight:400;letter-spacing:.01em}

/* the top of the page: its name, a planet, a ship */
.scene{position:relative;height:270px}
.logo{position:absolute;left:-8px;top:26px;width:560px;max-width:100%;z-index:2;overflow:visible}
.planet{position:absolute;right:-60px;top:-34px;width:430px}
.ship{position:absolute;right:300px;top:150px;width:190px;transform:rotate(-14deg);z-index:3;overflow:visible}
.rock{overflow:visible}.scene .rock{position:absolute}
.r1{width:104px;right:-92px;top:236px}.r2{width:66px;left:-104px;top:178px}

/* the character's window: dark glass, a thick mint edge that stops short along the top */
.frame{position:relative;isolation:isolate;margin-top:10px;padding:32px 34px 34px;border-radius:34px;background:linear-gradient(180deg,rgba(13,30,40,.97),rgba(16,22,48,.97));box-shadow:0 0 0 5px var(--ink),0 9px 0 5px var(--ink),0 0 44px 6px rgba(80,245,170,.4)}
.edge{position:absolute;inset:0;border-radius:inherit;border:11px solid var(--mint);border-top-width:9px;box-shadow:inset 0 0 0 2px #2f9c78;pointer-events:none;z-index:-1;
 -webkit-mask:linear-gradient(90deg,#000 84px,transparent 84px calc(100% - 84px),#000 calc(100% - 84px)) top/100% 44px no-repeat,linear-gradient(#000,#000) 0 44px/100% 100% no-repeat;mask:linear-gradient(90deg,#000 84px,transparent 84px calc(100% - 84px),#000 calc(100% - 84px)) top/100% 44px no-repeat,linear-gradient(#000,#000) 0 44px/100% 100% no-repeat}
.top{display:flex;gap:46px;align-items:center}
.portrait{position:relative;flex:none;width:204px}
.hex{position:relative;clip-path:polygon(50% 0,100% 25%,100% 75%,50% 100%,0 75%,0 25%);background:var(--aqua);aspect-ratio:.92}
.hex::before{content:"";position:absolute;inset:6px;clip-path:inherit;background:repeating-conic-gradient(from 0deg at 50% 62%,#8a4be0 0 15deg,#6a2fc4 15deg 30deg)}
.face{position:absolute;left:9%;width:82%;bottom:5%;overflow:visible}
.lv{position:absolute;right:-30px;bottom:-12px;width:108px;height:108px;display:grid;place-content:center;text-align:center;transform:rotate(7deg);color:var(--ink)}
.lv svg{position:absolute;inset:0}.lv span,.lv b{position:relative;line-height:1}.lv span{font-size:13px}.lv b{font-size:38px;margin-top:-2px}
.id{min-width:0;flex:1}
h1{font-size:clamp(34px,5.4vw,60px);line-height:1.02;overflow-wrap:anywhere;color:#fff;-webkit-text-stroke:9px var(--ink);paint-order:stroke fill;transform:skewX(-8deg);transform-origin:0 100%;padding:2px 6px 8px}
.chips{display:flex;flex-wrap:wrap;gap:9px 10px;margin:8px 0 16px 6px}
.chips li{display:flex;align-items:center;gap:7px;color:var(--ink);background:#4fe8dc;border:3px solid var(--ink);padding:3px 14px 3px 9px;transform:skewX(-10deg);box-shadow:0 4px 0 var(--ink);overflow-wrap:anywhere;min-width:0}
.chips svg{width:25px;height:25px;flex:none}.chips .class{background:#c69bff}.chips .faction{background:#ffa348}.chips .realm{background:#ff9fcb}
dl{display:flex;flex-wrap:wrap;gap:10px 34px;padding-left:6px}
dt{font-size:15px;color:var(--lime)}dd{font-size:19px;line-height:1.25;color:#fff;overflow-wrap:anywhere}
.who{display:flex;flex-wrap:wrap;gap:10px;margin:0 0 18px 6px}
.who a{padding:10px 18px;min-height:44px;background:#0c4654;border:3px solid var(--ink);box-shadow:0 5px 0 var(--ink);text-decoration:none;transform:skewX(-10deg);overflow-wrap:anywhere}
.who a[aria-current]{background:var(--yellow);color:var(--ink)}

/* totals: teal screens, each with its picture in a dark tile */
.tiles{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:14px;margin:30px 0 0}
.tiles li{display:flex;align-items:center;gap:14px;background:var(--teal-face);border:4px solid var(--aqua);border-radius:7px;box-shadow:0 0 0 4px var(--ink),0 0 18px 4px rgba(80,245,220,.25);padding:10px 14px 10px 10px;min-width:0}
.tiles svg{flex:none;width:66px;height:66px;padding:6px;background:#0a1c28;border:2px solid #2b8f8c;border-radius:5px}
.tiles div{min-width:0}.tiles b{display:block;font-size:42px;line-height:1;color:#fff;text-shadow:0 3px 0 var(--ink)}.tiles span{display:block;line-height:1.2;color:#eaffd0}

/* a row's panel: ink outline, glowing edge, teal glass inside, two cut corners */
.panel{--c:var(--aqua);--l:var(--lime);--face:var(--teal-face);position:relative;isolation:isolate;padding:.1px 0;min-width:0}
.panel::before,.panel::after{content:"";position:absolute;z-index:-1;clip-path:var(--cut)}
.panel::before{inset:-5px -5px -11px;background:var(--ink)}.panel::after{inset:0;background:var(--c)}
.in{position:relative;margin:4px;clip-path:var(--cut);background:repeating-linear-gradient(0deg,rgba(160,255,240,.05) 0 2px,transparent 2px 6px),var(--face)}

/* the flight path the medals sit on */
.line{position:relative;margin-top:64px}
.line::before,.line::after{content:"";position:absolute;top:0;bottom:-30px;left:50%;transform:translateX(-50%);z-index:-1}
.line::before{width:20px;background:var(--ink);border-radius:10px}
.line::after{width:8px;background:repeating-linear-gradient(180deg,var(--mint) 0 22px,#1a5f86 22px 38px);border-radius:4px}
.chapter{padding-bottom:26px}
.chapter header{display:flex;align-items:center;justify-content:center;margin:16px 0 34px}
.world{width:134px;flex:none;margin-right:-26px;z-index:1}
.chapter h2{font-size:50px;line-height:1;transform:skewX(-10deg);background:#ff8a1f;border:5px solid var(--ink);box-shadow:0 7px 0 var(--ink),inset 0 5px 0 #ffc06e,inset 0 -7px 0 #e2591d;padding:9px 34px 13px 40px;width:max-content;max-width:100%}
.chapter h2 span{display:block;color:#fff;-webkit-text-stroke:8px var(--ink);paint-order:stroke fill}
.chapter header p{background:var(--ink);padding:9px 18px 6px 40px;margin-left:8px;transform:skewX(-10deg);width:max-content;max-width:100%;font-size:16px}
.row{display:grid;grid-template-columns:minmax(0,1fr) 84px minmax(0,1fr);align-items:center;margin-bottom:26px;grid-template-areas:"card m when"}
.row:nth-last-child(even){grid-template-areas:"when m card"}
.row .panel{grid-area:card}.when{grid-area:when;padding:0 6px;text-shadow:0 0 6px var(--ink),0 2px 0 var(--ink),0 0 3px var(--ink)}
.row:nth-last-child(even) .when{text-align:right}
.when b{display:block;font-size:23px;line-height:1.1;transform:skewX(-10deg);color:#fff}.when span{font-size:16px;color:#d9f9ff}
.medal{grid-area:m;width:70px;height:70px;justify-self:center}
.words,.fold summary{padding:13px 20px 14px 22px}
.panel .label{display:block;font-size:15px;line-height:1.3;color:var(--l)}
.panel strong{display:block;font-size:23px;line-height:1.15;color:#fff;overflow-wrap:anywhere;margin-top:1px;text-shadow:0 2px 0 rgba(22,10,48,.7)}
.panel .sub{display:block;font-size:16px;color:#e4f4ff;margin-top:3px;overflow-wrap:anywhere}
.post{display:block;width:100%;height:122px;border-bottom:4px solid var(--ink)}
.zone .panel{--c:var(--mint)}
.quest .panel{--c:#a88bff;--face:radial-gradient(120% 90% at 50% 112%,#6a3fd6 0,transparent 70%),linear-gradient(180deg,#3a2390,#2a1a6e)}
.creature .panel{--c:#3f9d8c;--face:linear-gradient(180deg,#12343f,#132a3a)}.creature .medal{width:52px;height:52px}.creature .panel strong{font-size:19px}.creature .words{padding:9px 20px 9px 22px}
.kill .panel{--c:#ff5fa8;--face:repeating-linear-gradient(115deg,rgba(255,95,168,.17) 0 16px,transparent 16px 34px),linear-gradient(180deg,#7a1c6b,#44146a)}
.kill .medal{width:88px;height:88px}.kill .panel strong{font-size:29px}.kill .words{padding:18px 22px 20px 24px}
.death .panel{--c:#8f83d8;--face:linear-gradient(180deg,#37306e,#231a52)}
.achievement .panel,.title .panel{--c:#ffab3d;--l:#fff0a0;--face:radial-gradient(60% 130% at 22% 45%,rgba(255,226,130,.3) 0,transparent 75%),linear-gradient(180deg,#6b4a16,#3d2710)}
.challenge .panel{--c:#4dd0ff;--face:radial-gradient(120% 90% at 50% 112%,#1c8fd0 0,transparent 70%),linear-gradient(180deg,#11518c,#123a72)}
.mark .panel{--c:#ff7d9a}
.path .panel{--c:#9bee6a;--face:linear-gradient(180deg,#1d6b46,#154a4a)}
.row.level,.row.level:nth-last-child(even){grid-template-columns:1fr minmax(0,470px) 1fr;grid-template-areas:". card when"}
.row.level{margin:34px 0 40px}.row.level .when,.row.level:nth-last-child(even) .when{text-align:left;padding-left:22px}
.row.level .medal{grid-area:card;width:112px;height:112px;z-index:2;justify-self:start;margin-left:-34px}
.level .panel{--c:#fff2a0;--face:linear-gradient(180deg,#ffd02e,#ff8a1f);--l:var(--ink)}
.level .words{position:relative;padding:20px 24px 22px 98px}.level .panel .label{font-size:18px}
.level .panel strong{font-size:50px;line-height:1;transform:skewX(-8deg);transform-origin:0 100%;-webkit-text-stroke:9px var(--ink);paint-order:stroke fill;padding-left:4px;text-shadow:none}
.rays{position:absolute;inset:0;background:repeating-conic-gradient(from 4deg at 12% 50%,rgba(255,255,255,.3) 0 8deg,transparent 8deg 20deg)}

.fold summary{cursor:pointer;list-style:none}.fold summary::-webkit-details-marker{display:none}
.more{display:inline-block;margin-top:10px;background:var(--yellow);color:var(--ink);border:3px solid var(--ink);box-shadow:0 4px 0 var(--ink);padding:6px 18px;transform:skewX(-10deg);font-size:16px}
.more i{font-style:normal}.more .c,details[open] .more .o{display:none}details[open] .more .c{display:inline}
summary:hover .more{background:#fff0a0}summary:focus-visible,.who a:focus-visible{outline:none}summary:focus-visible .more,.who a:focus-visible{outline:4px solid #fff;outline-offset:2px}
.fold ul{border-top:4px solid var(--ink);background:rgba(13,4,34,.42);padding:8px 20px 14px 22px}
.fold li{display:flex;justify-content:space-between;gap:2px 16px;flex-wrap:wrap;padding:7px 0;border-bottom:2px solid rgba(200,190,255,.2)}.fold li:last-child{border:0}
.fold li span{overflow-wrap:anywhere;min-width:0}.fold time{color:#cfd3ff;font-size:15px}

.start{margin-top:18px;position:relative;display:flex;align-items:center;flex-direction:column;gap:6px;text-align:center}
.start b{display:block;font-size:30px;transform:skewX(-8deg);color:var(--yellow);-webkit-text-stroke:7px var(--ink);paint-order:stroke fill}
.start p{text-shadow:0 2px 0 var(--ink),0 0 5px var(--ink)}
.rock.big{width:190px;flex:none}
.empty{margin-top:44px}.empty .in{display:flex;align-items:center;gap:26px;padding:26px 28px}
.empty h2{font-size:36px;line-height:1.1;color:var(--lime);transform:skewX(-8deg);margin-bottom:8px;text-shadow:0 3px 0 var(--ink)}.empty p{font-size:19px}
footer{text-align:center;font-size:14px;color:#e6deff;margin-top:44px;text-shadow:0 1px 3px var(--ink)}

@media (max-width:1300px){.r1{right:4px;top:200px;width:70px}.r2{display:none}.planet{right:-30px}}
@media (max-width:860px){
 .scene{height:216px;margin:0 -16px;overflow:hidden}.logo{left:0;right:0;margin:0 auto;top:62px;width:420px;max-width:98%}.planet{width:250px;right:-46px;top:-40px}.ship{width:104px;right:auto;left:28px;top:4px}.r1{display:none}
 .frame{padding:26px 20px 24px;border-radius:28px;margin-left:-4px;margin-right:-4px}.edge{border-width:8px;border-top-width:7px}
 .top{flex-direction:column;gap:18px;text-align:center}.portrait{width:172px}.lv{right:-34px;width:98px;height:98px}
 .id{width:100%}h1{font-size:clamp(32px,9.5vw,52px);transform-origin:50% 50%}.chips{justify-content:center;margin-left:0}dl{justify-content:center;gap:10px 28px;padding:0}
 .tiles{grid-template-columns:repeat(2,minmax(0,1fr));gap:14px 13px;margin-top:26px}.tiles li{padding:7px;gap:9px}.tiles b{font-size:32px}.tiles svg{width:46px;height:46px;padding:3px}.tiles span{font-size:15px}
 .line{margin-top:48px}.line::before,.line::after{left:30px}
 .chapter header{justify-content:flex-start;margin:10px 0 24px -6px}.world{width:92px;margin-right:-22px}.chapter h2{font-size:36px;padding:7px 24px 10px 30px}.chapter header>div{min-width:0}.chapter header p{font-size:15px;padding:8px 14px 5px 28px;margin-left:6px;line-height:1.25}
 .row,.row:nth-last-child(even){grid-template-columns:60px minmax(0,1fr);grid-template-areas:"m when" "m card";column-gap:10px;margin-bottom:24px}
 .when,.row:nth-last-child(even) .when{text-align:left;padding:0 0 9px 2px;display:flex;align-items:baseline;gap:9px;flex-wrap:wrap}.when b{font-size:19px}.when span{font-size:15px}
 .medal{width:60px;height:60px}.kill .medal{width:70px;height:70px;margin-left:-5px}
 .row.level,.row.level:nth-last-child(even){grid-template-columns:60px minmax(0,1fr);grid-template-areas:"m when" "m card"}.row.level{margin:26px 0 30px}.row.level .when,.row.level:nth-last-child(even) .when{padding-left:26px}
 .row.level .medal{grid-area:m;width:92px;height:92px;margin-left:-14px}.level .words{padding:16px 12px 18px 34px}.level .panel strong{font-size:40px}
 .panel strong{font-size:21px}.kill .panel strong{font-size:25px}.creature .panel strong{font-size:18px}.post{height:86px}
 .empty .in{flex-direction:column;text-align:center;gap:10px}
}
@media (max-width:380px){.tiles li{gap:7px}.tiles svg{width:38px;height:38px}.tiles span{font-size:14px}}
@media (max-width:340px){.tiles{grid-template-columns:minmax(0,1fr)}}
@media (prefers-reduced-motion:no-preference){
 .tw{animation:tw 4s ease-in-out infinite}.t1{animation-delay:-1.3s}.t2{animation-delay:-2.6s}@keyframes tw{50%{opacity:.25}}
 .ship{animation:fly 6s ease-in-out infinite}@keyframes fly{50%{transform:translate(10px,-12px) rotate(-10deg)}}
 .flame{transform-origin:80px 85px;animation:burn .5s ease-in-out infinite alternate}@keyframes burn{to{transform:scaleX(.8)}}
 .scene .rock,.rock.big{animation:bob 7s ease-in-out infinite}@keyframes bob{50%{transform:translateY(-9px) rotate(2deg)}}
 .eyes{transform-origin:120px 129px;animation:blink 6s infinite}@keyframes blink{0%,95%,100%{transform:none}97.5%{transform:scaleY(.1)}}
 .fresh .panel,.fresh .medal{animation:pop .7s cubic-bezier(.3,1.7,.5,1)}@keyframes pop{0%{transform:scale(.6)}}
}
@media (prefers-reduced-motion:reduce){html{scroll-behavior:auto}}
"""
STYLE = STYLE.replace("@DISPLAY@", journey_fonts.DISPLAY).replace("@TEXT@", journey_fonts.TEXT)

# Asks for a newer story every 30 s while someone is looking; the opened rows and the place on the page stay.
SCRIPT = """
const app = document.getElementById('app');
let v = app.dataset.v, busy = false;
async function check() {
  if (busy || document.hidden || !getSelection().isCollapsed) return;
  busy = true;
  try {
    const q = new URLSearchParams(location.search); q.set('v', v);
    const r = await fetch('/api/page?' + q, {signal: AbortSignal.timeout(20000)});
    if (r.status === 200) show(await r.json());
  } catch (e) {} finally { busy = false; }
}
function show(d) {
  const all = s => [...app.querySelectorAll(s)];
  const open = new Set(all('details[open]').map(e => e.dataset.k)), had = new Set(all('[data-r]').map(e => e.dataset.r));
  const focus = document.activeElement?.closest('details')?.dataset.k, tab = document.activeElement?.closest('.who a')?.href;
  // The rows from the top of the screen down: the first one still there afterwards keeps its place (one can fold away)
  const seen = scrollY > 80 ? all('[data-r]').map(e => [e.dataset.r, e.getBoundingClientRect()]).filter(([, b]) => b.bottom > 0) : [];
  app.innerHTML = d.html; v = d.v;
  for (const e of all('details')) {
    if (open.has(e.dataset.k)) e.open = true;
    if (focus && focus === e.dataset.k) e.querySelector('summary').focus({preventScroll: true});
  }
  if (tab) all('.who a').find(e => e.href === tab)?.focus({preventScroll: true});
  for (const e of all('[data-r]')) if (!had.has(e.dataset.r)) e.classList.add('fresh');
  const now = new Map(all('[data-r]').map(e => [e.dataset.r, e])), same = seen.find(([k]) => now.has(k));
  if (same) scrollBy({top: now.get(same[0]).getBoundingClientRect().top - same[1].top, behavior: 'instant'});
}
setInterval(check, 30000);
document.addEventListener('visibilitychange', check);
"""
CSP = ("default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:; connect-src 'self'; base-uri 'none'; form-action 'none'; "
       f"frame-ancestors 'self'; script-src 'sha256-{base64.b64encode(hashlib.sha256(SCRIPT.encode()).digest()).decode()}'")

TOP = (f'<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">'
       f'<meta name="theme-color" content="#1c0c52"><title>Journey</title><link rel="icon" href="data:image/svg+xml,{quote(ICON_SVG)}">'
       f'<link rel="apple-touch-icon" href="{ICON_PNG}"><style>{STYLE}</style></head><body>{SYMBOLS}{sky()}<div class="wrap">'
       f'<div class="scene">{PLANET}{SHIP}{rock("r1", "#ff8fc0", "#d9559a", "#ffd93b")}{rock("r2")}{LOGO}</div>')


def full_page(html, version):
    return (TOP + f'<main id="app" data-v="{version}">{html}</main><footer>A fan page for a WildStar character. All drawings are our own. WildStar belongs to NCSOFT. <a href="/add">Add notes</a></footer></div>'
            f"<script>{SCRIPT}</script></body></html>")


# --- Adding notes by hand ---------------------------------------------------------------------

# Takes the add-on's copied text ("Journey 1", then time;kind;text lines) or the game's saved file, wherever it was put.
# Other players' names, which add-ons before 0.2.3 wrote down, don't leave the browser.
ADD_SCRIPT = r"""
const $ = id => document.getElementById(id), say = (t, bad) => { $('said').textContent = t; $('said').className = bad ? 'bad' : ''; };
function read(text) {
  let raw = text.split(/\r?\n/);
  if (/^\s*(<\?xml|<)/.test(text)) {
    const doc = new DOMParser().parseFromString(text, 'text/xml');
    if (doc.querySelector('parsererror')) return [];
    raw = [...doc.querySelectorAll('N')].map(n => n.getAttribute('V') || '');
  }
  const all = raw.map(l => /^\s*(\d{9,11});([\w-]+);(.*)$/.exec(l)).filter(Boolean).map(m => [Number(m[1]), m[2], m[3].trim()]);
  const mine = new Set(), creatures = new Set(), player = t => t.includes(' type Player ');
  for (const [, kind, t] of all) {
    if (kind === 'who') mine.add(t.split(' |')[0]);
    if (kind === 'foe' && !player(t)) creatures.add(t.replace(/ id \d+ .*$/, ''));
  }
  return all.filter(n => {
    const [, kind, t] = n;
    if (kind === 'shape' || kind === 'foe-end') return false;
    if (kind === 'foe') return !player(t);
    if (kind === 'death') return t.endsWith('(me)');
    if (kind !== 'kill') return true;
    const at = t.lastIndexOf(' by ');
    if (at < 0 || !creatures.has(t.slice(0, at))) return false;
    if (!mine.has(t.slice(at + 4))) n[2] = t.slice(0, at) + ' by ?';
    return true;
  });
}
$('file').addEventListener('change', async e => {
  const f = e.target.files[0];
  if (f) { $('notes').value = await f.text(); say('Read ' + f.name + '. Now press Add.'); }
});
$('form').addEventListener('submit', async e => {
  e.preventDefault();
  const lines = read($('notes').value), headers = {'Content-Type': 'application/json'}, player = $('player').value;
  if (!lines.length) return say("There are no notes in that. In the game, type /journey copy, press the button, and paste here.", true);
  if ($('key') && $('key').value) headers['X-Journey-Key'] = $('key').value.trim();
  $('go').disabled = true; say('Adding...');
  try {
    let added = 0;
    for (let i = 0; i < lines.length; i += 2000) {
      const r = await fetch('/api/notes', {method: 'POST', headers, body: JSON.stringify({player, lines: lines.slice(i, i + 2000)})});
      const d = await r.json();
      if (!d.ok) throw new Error(d.error);
      added += d.added;
    }
    say(added ? `Done: ${added} new.` : 'Nothing new: the page has all of these already.');
    $('notes').value = ''; $('file').value = '';
  } catch (err) { say("That didn't work: " + err.message + '.', true); } finally { $('go').disabled = false; }
});
"""
ADD_STYLE = """
.add{max-width:720px;margin:0 auto}.add h1{font-size:clamp(34px,6vw,52px)}.add form{display:grid;gap:18px;margin-top:20px}
.add label{display:grid;gap:7px;font-size:18px}.add textarea,.add input,.add select{width:100%;font:600 16px/1.4 inherit;color:#fff;background:#0a1c28;border:3px solid var(--aqua);border-radius:7px;padding:11px 12px}
.add textarea{min-height:190px;resize:vertical}.add button{justify-self:start;font:600 20px/1 "Journey Text",sans-serif;padding:14px 26px;min-height:48px;color:var(--ink);background:var(--yellow);border:3px solid var(--ink);border-radius:7px;box-shadow:0 5px 0 var(--ink);cursor:pointer}
.add button:disabled{opacity:.6}.add :focus-visible{outline:3px solid #fff;outline-offset:3px}#said{min-height:1.5em;font-size:18px;color:var(--mint)}#said.bad{color:#ffb3cf}
"""
ADD_CSP = CSP.split("script-src")[0] + f"script-src 'sha256-{base64.b64encode(hashlib.sha256(ADD_SCRIPT.encode()).digest()).decode()}'"


def add_page(players, key):
    options = "".join(f"<option>{escape(p)}</option>" for p in players)
    who = f'<label>Player<select id="player">{options}</select></label>' if len(players) > 1 else f'<input type="hidden" id="player" value="{escape(players[0])}">'
    key = '<label>Your password<input id="key" type="password" autocomplete="current-password"></label>' if key else ""
    return (TOP.replace("</style>", ADD_STYLE + "</style>", 1).replace("<title>Journey", "<title>Add notes - Journey")
            + f'<main class="add"><h1>Add your notes</h1><p>In the game, type <b>/journey copy</b>, press <b>Copy my notes</b>, and paste them here. '
              f'Sending the same notes again is fine: only new ones are added.</p><form id="form">{who}'
              f'<label>Paste here<textarea id="notes" spellcheck="false" autocomplete="off"></textarea></label>'
              f'<label>Or pick the game\'s saved file, Journey_0_Acct.xml<input id="file" type="file" accept=".xml,.txt"></label>{key}'
              f'<button id="go">Add</button><p id="said" role="status"></p></form><p><a href="/">Back to the page</a></p></main></div>'
              f"<script>{ADD_SCRIPT}</script></body></html>")
