#!/usr/bin/env python3
"""Render the landing site icons and share card from site/brand.

Usage: capture-site-brand.py [--chrome PATH]

The card is 1200x630 into site/assets/img/og.png. The two icons are rendered
from brand/mark.svg and brand/touch-icon.svg through brand/icon.html. Needs a
Chrome or Chromium binary; pass one with --chrome or CHROME when it is not on
the PATH. Files are replaced only after every capture passes its checks.
"""

from __future__ import annotations

import argparse
import os
import shutil
import struct
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BRAND = ROOT / "site" / "brand"
OUT = ROOT / "site"
CARD = BRAND / "card.html"
ICON = BRAND / "icon.html"
OG = OUT / "assets" / "img" / "og.png"
FAVICON = BRAND / "favicon-32.png"
TOUCH = BRAND / "apple-touch-icon.png"
TIMEOUT = 90
CHROME_NAMES = ("google-chrome-stable", "google-chrome", "chromium", "chromium-browser")


def is_executable(path: str) -> bool:
    return Path(path).is_file() and os.access(path, os.X_OK)


def find_chrome(explicit: str | None) -> str:
    for candidate in (explicit, os.environ.get("CHROME")):
        if candidate:
            if not is_executable(candidate):
                sys.exit(f"not an executable Chrome: {candidate}")
            return candidate
    for name in CHROME_NAMES:
        found = shutil.which(name)
        if found:
            return found
    sys.exit("no Chrome or Chromium found; pass --chrome PATH or set CHROME")


def run_chrome(chrome: str, url: str, width: int, height: int, extra: list[str], profile: str) -> str:
    cmd = [
        chrome,
        "--headless=new",
        "--disable-gpu",
        "--hide-scrollbars",
        "--no-first-run",
        "--no-default-browser-check",
        "--force-device-scale-factor=1",
        "--run-all-compositor-stages-before-draw",
        f"--window-size={width},{height}",
        "--virtual-time-budget=3000",
        f"--user-data-dir={profile}",
        *extra,
        url,
    ]
    try:
        result = subprocess.run(cmd, capture_output=True, text=True, timeout=TIMEOUT)
    except subprocess.TimeoutExpired:
        sys.exit(f"chrome timed out after {TIMEOUT}s on {url}")
    if result.returncode != 0:
        sys.exit(f"chrome failed on {url}:\n{result.stderr.strip()}")
    return result.stdout


def verify(path: Path, width: int, height: int, min_bytes: int = 1024) -> int:
    if not path.is_file():
        sys.exit(f"no image written for {path}")
    data = path.read_bytes()
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        sys.exit(f"{path} is not a PNG")
    got_w, got_h = struct.unpack(">II", data[16:24])
    if (got_w, got_h) != (width, height):
        sys.exit(f"{path} is {got_w}x{got_h}, expected {width}x{height}")
    if len(data) < min_bytes:
        sys.exit(f"{path} is {len(data)} bytes, too small to be a real image")
    return len(data)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--chrome", help="path to a Chrome or Chromium binary")
    args = parser.parse_args()

    for source in (CARD, ICON, BRAND / "mark.svg", BRAND / "touch-icon.svg"):
        if not source.is_file():
            sys.exit(f"missing source: {source}")

    chrome = find_chrome(args.chrome)
    outputs = [
        (CARD.as_uri(), 1200, 630, OG),
        (f"{ICON.as_uri()}#mark.svg", 32, 32, FAVICON),
        (f"{ICON.as_uri()}#touch-icon.svg", 180, 180, TOUCH),
    ]

    with tempfile.TemporaryDirectory(prefix="okf-wiki-brand-", dir="/tmp/opencode" if Path("/tmp/opencode").is_dir() else None) as stage:
        staged: list[tuple[Path, Path, int]] = []
        for i, (url, width, height, target) in enumerate(outputs):
            profile = str(Path(stage) / f"profile-{i}")
            shot = Path(stage) / target.name
            print(f"rendering {target.relative_to(ROOT)} ({width}x{height})")
            run_chrome(chrome, url, width, height, [f"--screenshot={shot}"], profile)
            min_bytes = 8 * 1024 if target == OG else 512
            size = verify(shot, width, height, min_bytes)
            staged.append((shot, target, size))
        for shot, target, size in staged:
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(shot, target)
            print(f"wrote {target.relative_to(ROOT)} ({size // 1024 or 1} KB)")


if __name__ == "__main__":
    main()
