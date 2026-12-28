#!/usr/bin/env python3
"""Render an ANSI terminal dump (tmux capture-pane -e -p) to a PNG window.

usage: render_ansi.py <input.ans> <output.png> <cols> <rows> [title]

Requires Pillow and macOS fonts (Menlo, Apple Braille, Apple Symbols).
Each glyph uses the first font in FONT_CHAIN that actually has it, so
braille chart cells and symbols do not fall back to empty boxes.
"""
import re
import sys

from PIL import Image, ImageDraw, ImageFont

FS = 20
FONT_CHAIN = [
    ("/System/Library/Fonts/Menlo.ttc", 0),
    ("/System/Library/Fonts/Apple Braille.ttf", 0),
    ("/System/Library/Fonts/Apple Symbols.ttf", 0),
    ("/System/Library/Fonts/Supplemental/Arial Unicode.ttf", 0),
    ("/System/Library/Fonts/Supplemental/STIXSizOneSymBol.otf", 0),
]
BOLD_FONT = ("/System/Library/Fonts/Menlo.ttc", 1)

DEFAULT_FG = (214, 218, 226)
DEFAULT_BG = (30, 32, 37)
BAR_BG = (42, 44, 50)
BASE16 = [
    (40, 43, 51), (224, 108, 117), (152, 195, 121), (229, 192, 123),
    (97, 175, 239), (198, 120, 221), (86, 182, 194), (171, 178, 191),
    (92, 99, 112), (240, 128, 136), (170, 215, 140), (240, 210, 140),
    (120, 190, 250), (215, 140, 235), (110, 200, 210), (235, 238, 245),
]
SGR = re.compile(r"\x1b\[([0-9;]*)m")


def load_fonts():
    fonts = [ImageFont.truetype(path, FS, index=idx) for path, idx in FONT_CHAIN]
    bold = ImageFont.truetype(BOLD_FONT[0], FS, index=BOLD_FONT[1])
    return fonts, bold


def glyph_bytes(font, ch):
    im = Image.new("L", (FS * 2, FS * 2), 0)
    ImageDraw.Draw(im).text((0, 0), ch, font=font, fill=255)
    return im.tobytes()


def make_font_picker(fonts):
    missing = glyph_bytes(fonts[0], "\uffff")
    cache = {}

    def pick(ch):
        if ch not in cache:
            cache[ch] = fonts[0]
            for font in fonts:
                if ch == " " or glyph_bytes(font, ch) != missing:
                    cache[ch] = font
                    break
        return cache[ch]

    return pick


def color256(n):
    if n < 16:
        return BASE16[n]
    if n < 232:
        n -= 16
        steps = [0, 95, 135, 175, 215, 255]
        return (steps[n // 36], steps[(n // 6) % 6], steps[n % 6])
    v = 8 + (n - 232) * 10
    return (v, v, v)


def blank_style():
    return {"fg": None, "bg": None, "bold": False, "dim": False, "rev": False}


def parse_line(line):
    """Return a list of (text, style) runs for one line of ANSI text."""
    style = blank_style()
    pos = 0
    runs = []
    for m in SGR.finditer(line):
        if m.start() > pos:
            runs.append((line[pos:m.start()], dict(style)))
        pos = m.end()
        codes = [int(c) if c else 0 for c in m.group(1).split(";")]
        i = 0
        while i < len(codes):
            c = codes[i]
            if c == 0:
                style = blank_style()
            elif c == 1:
                style["bold"] = True
            elif c == 2:
                style["dim"] = True
            elif c == 22:
                style["bold"] = style["dim"] = False
            elif c == 7:
                style["rev"] = True
            elif c == 27:
                style["rev"] = False
            elif 30 <= c <= 37:
                style["fg"] = BASE16[c - 30]
            elif c == 39:
                style["fg"] = None
            elif 40 <= c <= 47:
                style["bg"] = BASE16[c - 40]
            elif c == 49:
                style["bg"] = None
            elif 90 <= c <= 97:
                style["fg"] = BASE16[c - 90 + 8]
            elif 100 <= c <= 107:
                style["bg"] = BASE16[c - 100 + 8]
            elif c in (38, 48) and i + 1 < len(codes):
                key = "fg" if c == 38 else "bg"
                if codes[i + 1] == 5 and i + 2 < len(codes):
                    style[key] = color256(codes[i + 2])
                    i += 2
                elif codes[i + 1] == 2 and i + 4 < len(codes):
                    style[key] = tuple(codes[i + 2:i + 5])
                    i += 4
            i += 1
    if pos < len(line):
        runs.append((line[pos:], dict(style)))
    return runs


def resolve(style):
    fg = style["fg"] or DEFAULT_FG
    bg = style["bg"] or DEFAULT_BG
    if style["rev"]:
        fg, bg = bg, fg
    if style["dim"]:
        fg = tuple(int(f * 0.55 + b * 0.45) for f, b in zip(fg, bg))
    return fg, bg


def render(src, dst, cols, rows, title):
    fonts, bold_font = load_fonts()
    pick = make_font_picker(fonts)
    regular = fonts[0]
    cw = round(regular.getlength("M"))
    ch = int(FS * 1.42)

    pad, bar, inset = 90, 44, 28
    width = cols * cw + inset * 2 + pad * 2
    height = rows * ch + inset // 2 + bar + pad * 2 + 20

    # Gradient backdrop with rounded window corners, like a desktop capture.
    backdrop = Image.new("RGB", (width, height))
    px = backdrop.load()
    for y in range(height):
        for x in range(width):
            t = (x / width + y / height) / 2
            px[x, y] = (int(14 + 40 * t), int(56 + 60 * t), int(104 + 70 * t))
    # Outer corners stay transparent so no background colour shows past the rounding.
    outer_mask = Image.new("L", (width, height), 0)
    ImageDraw.Draw(outer_mask).rounded_rectangle([0, 0, width - 1, height - 1], radius=36, fill=255)
    img = backdrop.convert("RGBA")
    img.putalpha(outer_mask)

    win_w, win_h = width - pad * 2, height - pad * 2
    win = Image.new("RGB", (win_w, win_h), DEFAULT_BG)
    win_mask = Image.new("L", (win_w, win_h), 0)
    ImageDraw.Draw(win_mask).rounded_rectangle([0, 0, win_w - 1, win_h - 1], radius=16, fill=255)
    wd = ImageDraw.Draw(win)
    wd.rectangle([0, 0, win_w, bar], fill=BAR_BG)
    for i, col in enumerate([(255, 95, 87), (254, 188, 46), (40, 200, 64)]):
        cx = 28 + i * 30
        wd.ellipse([cx - 8, bar // 2 - 8, cx + 8, bar // 2 + 8], fill=col)
    tw = wd.textlength(title, font=regular)
    wd.text(((win_w - tw) / 2, bar // 2 - 12), title, font=regular, fill=(170, 174, 184))

    with open(src, encoding="utf-8", errors="replace") as f:
        lines = f.read().split("\n")[:rows]
    lines += [""] * (rows - len(lines))

    ox, oy = inset, bar + 10
    for r, line in enumerate(lines):
        x = ox
        y = oy + r * ch
        for text, style in parse_line(line):
            fg, bg = resolve(style)
            for c in text:
                if c == "\t":
                    c = " "
                if bg != DEFAULT_BG:
                    wd.rectangle([x, y, x + cw, y + ch], fill=bg)
                if c.strip():
                    font = pick(c)
                    if style["bold"] and font is regular:
                        font = bold_font
                    wd.text((x, y + 2), c, font=font, fill=fg)
                x += cw

    win_rgba = win.convert("RGBA")
    win_rgba.putalpha(win_mask)
    img.alpha_composite(win_rgba, (pad, pad))
    img.save(dst, optimize=True)
    print(f"{dst} {img.size}")


if __name__ == "__main__":
    if len(sys.argv) < 5:
        sys.exit(__doc__)
    render(sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4]),
           sys.argv[5] if len(sys.argv) > 5 else "Crona · Dev")
