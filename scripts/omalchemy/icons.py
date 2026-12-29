#!/usr/bin/env python3
"""Draws every default app icon of this fork from omalchemy's mark (icon.svg).

Upstream (yetone/alma) ships its own artwork under the same file names. After
a sync brings any of it back, run this again:

    python3 scripts/omalchemy/icons.py          write the icons  (needs Pillow)
    python3 scripts/omalchemy/icons.py --check  list the ones that differ

The sizes and file names are upstream's, so no code has to change. The
optional "alt1" icon and the chat's typing animation are not touched.
"""
import io
import re
import sys
from pathlib import Path

from PIL import Image, ImageChops, ImageDraw, ImageFilter

ROOT = Path(__file__).resolve().parents[2]
SVG = (Path(__file__).parent / "icon.svg").read_text()
VIEW = (180, 219)
WHITE, BLACK, DARK = (255, 255, 255), (0, 0, 0), (40, 44, 52)


def subpaths(d):
    """The path's closed outlines as points (absolute M L H V C Z only)."""
    out, pts, cur, cmd = [], [], (0.0, 0.0), None
    toks = re.findall(r"[A-Za-z]|-?\d*\.?\d+", d)
    i = 0

    def num():
        nonlocal i
        i += 1
        return float(toks[i - 1])

    while i < len(toks):
        if toks[i].isalpha():
            cmd = toks[i]
            i += 1
        if cmd == "Z":
            continue
        if cmd == "M":
            if pts:
                out.append(pts)
            cur = (num(), num())
            pts, cmd = [cur], "L"
        elif cmd == "L":
            cur = (num(), num())
            pts.append(cur)
        elif cmd == "H":
            cur = (num(), cur[1])
            pts.append(cur)
        elif cmd == "V":
            cur = (cur[0], num())
            pts.append(cur)
        elif cmd == "C":
            a, b, c, p = (num(), num()), (num(), num()), (num(), num()), cur
            for n in range(1, 17):
                t, u = n / 16, 1 - n / 16
                pts.append(tuple(u**3 * p[k] + 3 * u * u * t * a[k] + 3 * u * t * t * b[k] + t**3 * c[k] for k in (0, 1)))
            cur = c
        else:
            raise ValueError(f"path command {cmd} is not handled")
    return out + [pts]


SHAPES = [subpaths(d) for d in re.findall(r'<path d="([^"]+)"', SVG)]


def mark(size, height):
    """The mark's coverage, centred on a size x size canvas."""
    k = max(4, 2048 // size)
    s = size * k
    scale = height * s / VIEW[1]
    ox, oy = (s - VIEW[0] * scale) / 2, (s - VIEW[1] * scale) / 2
    full = Image.new("L", (s, s), 0)
    for outer, *holes in SHAPES:
        one = Image.new("L", (s, s), 0)
        d = ImageDraw.Draw(one)
        for pts, v in [(outer, 255)] + [(h, 0) for h in holes]:
            d.polygon([(ox + x * scale, oy + y * scale) for x, y in pts], fill=v)
        full = ImageChops.lighter(full, one)
    return full.resize((size, size), Image.LANCZOS)


def flat(size, height, ink, paper=None):
    """The mark in ink, on paper or on nothing."""
    m = mark(size, height)
    if paper is None:
        im = Image.new("RGBA", (size, size), ink + (0,))
        im.putalpha(m)
        return im
    im = Image.new("RGB", (size, size), paper)
    im.paste(ink, (0, 0), m)
    return im


def outline(size, height):
    """The mark's edges alone, in white (Xiaomi's island cuts it to a circle)."""
    s = 768
    m = mark(s, height)
    im = Image.new("RGBA", (s, s), WHITE + (0,))
    im.putalpha(ImageChops.subtract(m, m.filter(ImageFilter.MinFilter(41))))
    return im.resize((size, size), Image.LANCZOS)


def tile(size):
    """macOS's icon grid: a white tile with a tenth of the canvas clear."""
    s = 2048
    box = (0.0977 * s, 0.0977 * s, 0.9023 * s, 0.9023 * s)
    shape = Image.new("L", (s, s), 0)
    ImageDraw.Draw(shape).rounded_rectangle(box, radius=0.18 * s, fill=255)
    shade = ImageChops.offset(shape, 0, int(0.008 * s)).filter(ImageFilter.GaussianBlur(0.01 * s))
    im = Image.new("RGBA", (s, s), BLACK + (0,))
    im.putalpha(shade.point(lambda v: v * 77 // 255))
    im.paste(WHITE + (255,), (0, 0), shape)
    im = im.resize((size, size), Image.LANCZOS)
    im.paste(BLACK + (255,), (0, 0), mark(size, 0.52))
    return im


def targets():
    """(path, image, save options) of every icon."""
    dn, an, ios = "desktop-native/", "android-native/app/src/main/res/", "ios-native/Alma/Resources/"
    xc, pub = ios + "Assets.xcassets/", "public/AppIcons/"

    for p in ("build/icon.png", pub + "alma.png", dn + "resources/icon.png", dn + "internal/app/hds_assets/alma-icon.png",
              dn + "internal/app/menus_assets/alma.png", dn + "internal/theme/assets/alma-icon.png",
              dn + "internal/theme/assets/appicon-default.png"):
        yield p, tile(512), {}
    for n in (16, 32, 128, 256, 512):
        yield f"{pub}AppIcon.iconset/icon_{n}x{n}.png", tile(n), {}
        yield f"{pub}AppIcon.iconset/icon_{n}x{n}@2x.png", tile(2 * n), {}
    for n in (16, 32, 64, 128, 256, 512, 1024):
        yield f"{pub}Assets.xcassets/AppIcon.appiconset/{n}-mac.png", tile(n), {}
    yield pub + "alma.icns", tile(1024), {}
    yield pub + "alma.ico", tile(256), {"sizes": [(n, n) for n in (16, 24, 32, 48, 64, 128, 256)]}
    yield pub + "appstore.png", flat(1024, 0.62, BLACK, WHITE), {}
    yield pub + "playstore.png", flat(512, 0.62, BLACK, WHITE), {}

    # Menu bar and tray: the template images are alpha only, the system inks them.
    yield pub + "almaTrayTemplate.png", flat(16, 0.94, BLACK), {}
    yield pub + "almaTrayTemplate@2x.png", flat(32, 0.94, BLACK), {}
    for n in ("almaTrayTemplate@2x.png", "almaTrayTemplateDark@2x.png"):
        yield dn + "internal/app/menus_assets/" + n, flat(36, 0.94, BLACK), {}
    for p, n in ((pub + "almaTray.png", 20), (pub + "almaTray@2x.png", 40), (dn + "internal/app/menus_assets/almaTray@2x.png", 40)):
        yield p, tray(n), {}

    web = dn + "resources/web/"
    yield web + "apple-touch-icon.png", flat(180, 0.62, BLACK, WHITE), {}
    yield web + "icon-192.png", tile(192), {}
    yield web + "icon-512.png", tile(512), {}
    yield web + "icon-maskable-512.png", flat(512, 0.52, BLACK, WHITE), {}

    # Android's adaptive icons show the middle 66 of 108 units at least.
    d = an + "drawable-nodpi/"
    yield d + "app_icon_display.png", flat(1024, 0.62, BLACK, WHITE), {}
    yield d + "app_icon_display_dark.png", flat(512, 0.62, WHITE, DARK), {}
    yield d + "ic_launcher_foreground.png", flat(432, 0.40, BLACK, WHITE), {}
    yield d + "ic_launcher_dark_foreground.png", flat(432, 0.40, WHITE, DARK), {}
    yield d + "ic_launcher_monochrome.png", flat(432, 0.40, WHITE), {}
    for dpi, n in (("mdpi", 24), ("hdpi", 36), ("xhdpi", 48), ("xxhdpi", 72), ("xxxhdpi", 96)):
        for name in ("ic_stat_alma", "ic_stat_alma_live"):
            yield f"{an}drawable-{dpi}/{name}.png", flat(n, 0.90, WHITE), {}
        yield f"{an}drawable-{dpi}/ic_stat_alma_line.png", outline(n, 0.84), {}

    yield xc + "AppIcon-Display.imageset/icon.png", flat(1024, 0.62, BLACK, WHITE), {}
    yield xc + "AppIcon-Display.imageset/icon-dark.png", flat(512, 0.62, WHITE, DARK), {}
    yield xc + "AppIcon.appiconset/AppIcon-512@2x.png", flat(1024, 0.62, BLACK, WHITE), {}
    yield xc + "AppIcon.appiconset/AppIcon-dark.png", flat(1024, 0.62, WHITE, DARK), {}
    yield xc + "AppIcon.appiconset/AppIcon-tinted.png", flat(1024, 0.62, WHITE, BLACK), {}
    yield xc + "AppIconDark-Display.imageset/icon.png", flat(512, 0.62, WHITE, DARK), {}
    yield xc + "AppIconDark.appiconset/AppIconDark.png", flat(1024, 0.62, WHITE, DARK), {}
    for n in (2, 3):
        yield f"ios-native/AlmaWidgets/Assets.xcassets/AlmaMark.imageset/mark@{n}x.png", flat(40 * n, 0.72, BLACK, WHITE), {}
    # The layered icon (iOS 26): "ink" is upstream's drawing, "figure" the glass under it.
    yield ios + "AppIcon.icon/Assets/ink.png", Image.new("RGBA", (1024, 1024), (0, 0, 0, 0)), {}
    yield ios + "AppIcon.icon/Assets/figure.png", flat(1024, 0.62, BLACK), {}

    yield "website/docs-src/public/logo.png", tile(256), {}
    yield "website/assets/alma.png", tile(512), {}
    yield "website/assets/alma-64.png", tile(64), {}


def tray(size):
    """For bars that can't ink a template: black with a white rim, seen on both."""
    m = mark(1024, 0.86)
    rim = m.filter(ImageFilter.GaussianBlur(14)).point(lambda v: min(255, v * 6))
    im = Image.new("RGBA", (1024, 1024), WHITE + (0,))
    im.putalpha(rim)
    im.paste(BLACK + (255,), (0, 0), m)
    return im.resize((size, size), Image.LANCZOS)


def main():
    check, stale = "--check" in sys.argv[1:], []
    for rel, im, opts in targets():
        p = ROOT / rel
        if not p.exists():
            print(f"{rel}: upstream no longer has it, skipped", file=sys.stderr)
            continue
        buf = io.BytesIO()
        im.save(buf, {".png": "PNG", ".ico": "ICO", ".icns": "ICNS"}[p.suffix], **opts)
        if p.read_bytes() != buf.getvalue():
            stale.append(rel)
            if not check:
                p.write_bytes(buf.getvalue())
    print("\n".join(stale))
    print(f"{len(stale)} icons {'differ' if check else 'written'}", file=sys.stderr)
    return 1 if check and stale else 0


if __name__ == "__main__":
    sys.exit(main())
