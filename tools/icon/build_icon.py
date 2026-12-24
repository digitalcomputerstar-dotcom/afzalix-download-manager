"""Builds every app icon size from the Afzalix Download Manager icon master.

The design lives in art/afzal-download-manager-icon.svg (a bold "A" with a
download arrow cut out of its counter, on a blue-to-teal gradient tile);
art/Afzalix Download Manager.png is its 1024 px raster export and the file this
script reads. The artwork is already a finished, full-bleed app icon, so every
size is a plain Lanczos scale of the master (no crops).

Writes crates/app/assets/icons/app/mdm-<size>.png, mdm.ico (all sizes) and the
browser extension's icons. Run from the repository root: python -I tools/icon/build_icon.py
"""

from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[2]
SRC = ROOT / "art" / "Afzalix Download Manager.png"
APP = ROOT / "crates" / "app" / "assets" / "icons" / "app"
EXT = ROOT / "extension" / "icons"
SIZES = [16, 20, 24, 32, 48, 64, 128, 256]


def main() -> None:
    src = Image.open(SRC).convert("RGBA")
    icons = {}
    for size in SIZES:
        icons[size] = src.resize((size, size), Image.LANCZOS)
        icons[size].save(APP / f"mdm-{size}.png")
    big = icons[256]
    big.save(
        APP / "mdm.ico",
        sizes=[(s, s) for s in SIZES],
        append_images=[icons[s] for s in SIZES if s != 256],
    )
    for size in (16, 32, 48, 128):
        icons[size].save(EXT / f"icon-{size}.png")
    print("wrote", ", ".join(str(s) for s in SIZES), "+ mdm.ico + extension icons")


if __name__ == "__main__":
    main()
