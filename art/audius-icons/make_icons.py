"""Draws sample app icon concepts for an Audius-backed meowmux, as SVG.

The chosen icon is 04d-equalizer-no-eyes, exported to final/. The other
concepts stay here for reference; only final/ is kept in the repo.

Run: python3 make_icons.py  (writes every concept's SVG next to this file)
Style follows meowmux.jpg: night-city navy/violet, neon cyan line work,
warm orange accent.
"""

from pathlib import Path

OUT = Path(__file__).parent

CYAN = "#5ff3ff"
ORANGE = "#ffa733"
VIOLET = "#b26bff"

DEFS = f"""
<defs>
  <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
    <stop offset="0" stop-color="#1a1445"/>
    <stop offset="0.55" stop-color="#120d33"/>
    <stop offset="1" stop-color="#2a0f4a"/>
  </linearGradient>
  <radialGradient id="moon" cx="0.4" cy="0.4" r="0.6">
    <stop offset="0" stop-color="#f4f2ff"/>
    <stop offset="1" stop-color="#9fa6e8"/>
  </radialGradient>
  <linearGradient id="warm" x1="0" y1="0" x2="1" y2="0">
    <stop offset="0" stop-color="{CYAN}"/>
    <stop offset="1" stop-color="{ORANGE}"/>
  </linearGradient>
  <linearGradient id="bars" x1="0" y1="1" x2="0" y2="0">
    <stop offset="0" stop-color="{VIOLET}"/>
    <stop offset="0.6" stop-color="{CYAN}"/>
    <stop offset="1" stop-color="{ORANGE}"/>
  </linearGradient>
  <filter id="glow" x="-30%" y="-30%" width="160%" height="160%">
    <feGaussianBlur stdDeviation="14" result="b"/>
    <feMerge><feMergeNode in="b"/><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge>
  </filter>
  <filter id="softglow" x="-30%" y="-30%" width="160%" height="160%">
    <feGaussianBlur stdDeviation="6" result="b"/>
    <feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge>
  </filter>
  <clipPath id="tile"><rect width="1024" height="1024" rx="224"/></clipPath>
</defs>
"""

TILE = '<rect width="1024" height="1024" rx="224" fill="url(#bg)"/>'


def svg(body: str) -> str:
    return (
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" '
        'width="1024" height="1024">'
        f"{DEFS}<g clip-path=\"url(#tile)\">{TILE}{body}</g></svg>\n"
    )


# The cat head from the meowmux logo: round face, two pointed ears,
# and headphone cups on the sides.
def cat_head(cx, cy, s, stroke=CYAN, cup=ORANGE, face=True, width=34):
    def p(x, y):
        return f"{cx + x * s:.1f},{cy + y * s:.1f}"

    head = (
        f'<path d="M{p(-150, 40)} '
        f"C{p(-150, -60)} {p(-120, -110)} {p(-110, -120)} "
        f"L{p(-120, -230)} L{p(-40, -150)} "
        f"C{p(-15, -158)} {p(15, -158)} {p(40, -150)} "
        f"L{p(120, -230)} L{p(110, -120)} "
        f"C{p(120, -110)} {p(150, -60)} {p(150, 40)} "
        f'C{p(150, 140)} {p(80, 170)} {p(0, 170)} '
        f'C{p(-80, 170)} {p(-150, 140)} {p(-150, 40)} Z" '
        f'fill="none" stroke="{stroke}" stroke-width="{width * s:.1f}" '
        'stroke-linejoin="round"/>'
    )
    cups = "".join(
        f'<rect x="{cx + (sx * 170 - 45) * s:.1f}" y="{cy - 15 * s:.1f}" '
        f'width="{90 * s:.1f}" height="{150 * s:.1f}" rx="{40 * s:.1f}" '
        f'fill="#120d33" stroke="{cup}" stroke-width="{width * 0.9 * s:.1f}"/>'
        for sx in (-1, 1)
    )
    feats = ""
    if face:
        w = width * 0.75 * s
        feats = (
            f'<path d="M{p(-85, 30)} Q{p(-60, 5)} {p(-35, 30)}" fill="none" '
            f'stroke="{stroke}" stroke-width="{w:.1f}" stroke-linecap="round"/>'
            f'<path d="M{p(35, 30)} Q{p(60, 5)} {p(85, 30)}" fill="none" '
            f'stroke="{stroke}" stroke-width="{w:.1f}" stroke-linecap="round"/>'
            f'<path d="M{p(-30, 85)} Q{p(-15, 105)} {p(0, 85)} Q{p(15, 105)} {p(30, 85)}" '
            f'fill="none" stroke="{stroke}" stroke-width="{w:.1f}" '
            'stroke-linecap="round" stroke-linejoin="round"/>'
        )
    return head + cups + feats


def skyline(y=1024, color="#0b0826", seed=7):
    import random

    r = random.Random(seed)
    x, rects = 0, []
    while x < 1024:
        w = r.randint(50, 110)
        h = r.randint(90, 260)
        rects.append(f'<rect x="{x}" y="{y - h}" width="{w}" height="{h}" fill="{color}"/>')
        for wy in range(y - h + 20, y - 20, 34):
            for wx in range(x + 12, x + w - 12, 24):
                if r.random() < 0.25:
                    c = r.choice([CYAN, VIOLET, ORANGE])
                    rects.append(
                        f'<rect x="{wx}" y="{wy}" width="8" height="12" fill="{c}" opacity="0.55"/>'
                    )
        x += w + r.randint(2, 10)
    return "".join(rects)


ICONS = {}

# 1. The meowmux mascot mark, straight: neon cat with headphones.
ICONS["01-neon-cat"] = svg(
    f'<g filter="url(#glow)">{cat_head(512, 560, 1.55)}</g>'
)

# 2. Night city: moon behind the cat, skyline at the bottom.
ICONS["02-moonlit-city"] = svg(
    '<circle cx="700" cy="300" r="190" fill="url(#moon)" opacity="0.95" filter="url(#softglow)"/>'
    + skyline()
    + f'<g filter="url(#glow)">{cat_head(470, 600, 1.2)}</g>'
)

# 3. Play button with cat ears: the transport control becomes the cat.
ICONS["03-play-ears"] = svg(
    f'<g filter="url(#glow)" fill="none" stroke="{CYAN}" stroke-width="44" stroke-linejoin="round">'
    '<path d="M300 400 L285 200 L420 300 C480 285 544 285 604 300 L739 200 L724 400 '
    'C780 470 800 540 800 590 C800 750 670 850 512 850 C354 850 224 750 224 590 '
    'C224 540 244 470 300 400 Z"/>'
    "</g>"
    f'<path d="M455 490 L455 710 L640 600 Z" fill="{ORANGE}" stroke="{ORANGE}" '
    'stroke-width="30" stroke-linejoin="round" filter="url(#glow)"/>'
)

# 4. Equalizer cat: visualizer bars inside a cat-head outline.
bars = []
heights = [90, 180, 270, 220, 310, 250, 160, 90]
for i, h in enumerate(heights):
    x = 292 + i * 58
    bars.append(
        f'<rect x="{x}" y="{770 - h}" width="34" height="{h}" rx="14" fill="url(#bars)"/>'
    )
ICONS["04-equalizer-cat"] = svg(
    f'<g filter="url(#softglow)">{"".join(bars)}</g>'
    f'<g filter="url(#glow)" fill="none" stroke="{CYAN}" stroke-width="36" stroke-linejoin="round">'
    '<path d="M230 430 L215 180 L390 300 C470 280 554 280 634 300 L809 180 L794 430 '
    'C820 500 830 560 830 620 C830 790 700 880 512 880 C324 880 194 790 194 620 '
    'C194 560 204 500 230 430 Z"/></g>'
)

# 5. Paw print whose toe pads are headphone cups and whose pad is a play button.
ICONS["05-paw-play"] = svg(
    f'<g filter="url(#glow)">'
    f'<path d="M512 520 C640 520 760 640 760 750 C760 840 680 870 620 860 '
    f'C570 850 545 835 512 835 C479 835 454 850 404 860 C344 870 264 840 264 750 '
    f'C264 640 384 520 512 520 Z" fill="{CYAN}"/>'
    + "".join(
        f'<ellipse cx="{x}" cy="{y}" rx="68" ry="88" fill="{c}" transform="rotate({r} {x} {y})"/>'
        for x, y, r, c in [
            (290, 470, -25, CYAN),
            (420, 330, -8, ORANGE),
            (604, 330, 8, ORANGE),
            (734, 470, 25, CYAN),
        ]
    )
    + "</g>"
    '<path d="M470 620 L470 760 L590 690 Z" fill="#120d33" stroke="#120d33" '
    'stroke-width="18" stroke-linejoin="round"/>'
)

# 6. Sleepy cat on a waveform: dark, warm, for late-night listening.
wave = []
import math

for i in range(48):
    x = 112 + i * 17
    a = 30 + 150 * abs(math.sin(i * 0.37)) * math.exp(-((i - 24) / 18) ** 2)
    wave.append(
        f'<rect x="{x}" y="{780 - a / 2:.1f}" width="9" height="{a:.1f}" rx="4.5" '
        f'fill="{ORANGE if 18 <= i <= 29 else VIOLET}"/>'
    )
ICONS["06-wave-cat"] = svg(
    f'<g filter="url(#softglow)" opacity="0.9">{"".join(wave)}</g>'
    f'<g filter="url(#glow)">{cat_head(512, 420, 1.05, stroke=ORANGE, cup=CYAN)}</g>'
)


# --- Refinements of 04 (equalizer cat) and 05 (paw play) ---

# Smoother cat head than 04: rounded ear tips, wider cheeks.
EQ_HEAD = (
    "M262 430 L238 214 Q234 178 266 196 L402 290 Q512 262 622 290 "
    "L758 196 Q790 178 786 214 L762 430 C814 495 832 560 832 622 "
    "C832 792 690 872 512 872 C334 872 192 792 192 622 "
    "C192 560 210 495 262 430 Z"
)


def eq_bars(heights, width, gap, bottom, rx=None):
    total = len(heights) * width + (len(heights) - 1) * gap
    x0 = 512 - total / 2
    rx = width / 2 if rx is None else rx
    return "".join(
        f'<rect x="{x0 + i * (width + gap):.1f}" y="{bottom - h}" width="{width}" '
        f'height="{h}" rx="{rx}" fill="url(#bars)"/>'
        for i, h in enumerate(heights)
    )


def eq_outline(width=38, color=CYAN):
    return (
        f'<g filter="url(#glow)" fill="none" stroke="{color}" stroke-width="{width}" '
        f'stroke-linejoin="round"><path d="{EQ_HEAD}"/></g>'
    )


EYES = (
    f'<g filter="url(#softglow)" fill="none" stroke="{CYAN}" stroke-width="30" '
    'stroke-linecap="round">'
    '<path d="M356 440 C376 400 436 400 456 440"/><path d="M568 440 C588 400 648 400 668 440"/></g>'
)

CUPS = "".join(
    f'<rect x="{x}" y="520" width="96" height="190" rx="44" fill="#120d33" '
    f'stroke="{ORANGE}" stroke-width="34" filter="url(#glow)"/>'
    for x in (126, 802)
)

# 04a: symmetric bars read as a face, with the sleepy eyes from the mascot.
ICONS["04a-equalizer-face"] = svg(
    f'<g filter="url(#softglow)">{eq_bars([80, 150, 215, 250, 215, 150, 80], 44, 20, 745)}</g>'
    + EYES
    + eq_outline()
)

# 04b: 04a plus the orange headphone cups, closest to the meowmux mark.
ICONS["04b-equalizer-headphones"] = svg(
    f'<g filter="url(#softglow)">{eq_bars([80, 150, 215, 250, 215, 150, 80], 44, 20, 745)}</g>'
    + EYES
    + eq_outline()
    + CUPS
)

FACE_BARS = eq_bars([80, 150, 215, 250, 215, 150, 80], 44, 20, 745)

# 04d: 04a without eyes, bars left where they are, to compare like for like.
ICONS["04d-equalizer-no-eyes"] = svg(
    f'<g filter="url(#softglow)">{FACE_BARS}</g>' + eq_outline()
)

# 04e: 04a without eyes, bars taller and centred in the face instead.
ICONS["04e-equalizer-no-eyes-tall"] = svg(
    f'<g filter="url(#softglow)">'
    f'{eq_bars([110, 200, 290, 340, 290, 200, 110], 44, 20, 750)}</g>'
    + eq_outline()
)

# 04f: 04a with headphones worn properly: the band goes over the head
# behind the ears and the cups sit high on the sides, at ear level.
EAR_BAND = (
    f'<path d="M226 400 C226 150 798 150 798 400" fill="none" stroke="{ORANGE}" '
    'stroke-width="30" stroke-linecap="round" filter="url(#glow)"/>'
)
EAR_CUPS = "".join(
    f'<rect x="{x}" y="320" width="92" height="170" rx="42" fill="#120d33" '
    f'stroke="{ORANGE}" stroke-width="32" filter="url(#glow)"/>'
    for x in (180, 752)
)
ICONS["04f-equalizer-ear-headphones"] = svg(
    EAR_BAND
    + f'<g filter="url(#softglow)">{FACE_BARS}</g>'
    + EYES
    + eq_outline()
    + EAR_CUPS
)

# 04c: built for small sizes: five thick bars, heavier outline, no face.
ICONS["04c-equalizer-bold"] = svg(
    f'<g filter="url(#softglow)">{eq_bars([150, 260, 360, 230, 300], 72, 26, 790, rx=22)}</g>'
    + eq_outline(width=54)
)

# 05a: paw play, tidied: even toes on an arc, rounder pad, rounded play mark.
TOES = [(296, 468, -28), (410, 318, -10), (614, 318, 10), (728, 468, 28)]
ICONS["05a-paw-play-refined"] = svg(
    f'<g filter="url(#glow)">'
    + "".join(
        f'<ellipse cx="{x}" cy="{y}" rx="70" ry="92" fill="{ORANGE}" '
        f'transform="rotate({r} {x} {y})"/>'
        for x, y, r in TOES
    )
    + f'<path d="M512 520 C660 520 772 640 772 756 C772 842 700 876 632 866 '
    'C584 858 552 840 512 840 C472 840 440 858 392 866 C324 876 252 842 252 756 '
    f'C252 640 364 520 512 520 Z" fill="{CYAN}"/></g>'
    '<path d="M474 628 L474 752 L580 690 Z" fill="#120d33" stroke="#120d33" '
    'stroke-width="34" stroke-linejoin="round"/>'
)


def main():
    for name, body in ICONS.items():
        (OUT / f"{name}.svg").write_text(body)
        print(name)


if __name__ == "__main__":
    main()
