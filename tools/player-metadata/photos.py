#!/usr/bin/env python3
"""Fills player_photo from photos.csv, and downloads the photos to PLAYER_IMAGES_DIR.

Two steps, in this order, so that no photo is shown without its credit: with no
--download it loads the table. Needs only Python 3 and psql. See README.md.
"""

import argparse
import http.client
import os
import time
import urllib.error
import urllib.request
from pathlib import Path

import load

PHOTOS_FILE = Path(__file__).with_name("photos.csv")
EXCLUDED_FILE = Path(__file__).with_name("photos_excluded.txt")
FIELDS = ("image_url", "source_url", "author", "license", "license_url")
COLUMNS = ("player_id", "source_url", "author", "license", "license_url")

USER_AGENT = "almanaque-player-photos/1.0"
DOWNLOADED = "commons.txt"  # which image each file in the directory is: "<player_id> <image_url>", the last line wins
PAUSE = 1  # seconds between downloads; faster than this, Wikimedia starts to refuse them
ATTEMPTS = 8


def read_downloaded(directory):
    path = directory / DOWNLOADED
    lines = path.read_text(encoding="utf-8").splitlines() if path.exists() else []

    return {int(player_id): url for player_id, url in (line.split(" ", 1) for line in lines)}


def fetch(url):
    """The image, waiting when Wikimedia asks for fewer requests."""
    request = urllib.request.Request(url, headers={"User-Agent": USER_AGENT})
    for attempt in range(ATTEMPTS):
        try:
            with urllib.request.urlopen(request, timeout=60) as response:
                if not response.headers.get("Content-Type", "").startswith("image/"):
                    raise ValueError("not an image")
                return response.read()
        except urllib.error.HTTPError as error:
            if error.code not in (429, 503) or attempt == ATTEMPTS - 1:
                raise
            wait = error.headers.get("Retry-After") or ""
            time.sleep(int(wait) + 1 if wait.isdigit() else min(2 ** attempt, 60))

    raise AssertionError("unreachable")


def download(rows, directory, fetch=fetch, pause=PAUSE):
    """Leaves in the directory the photo of each row, except for who has one from FIFA.

    It can be stopped and run again: only what is missing or changed is downloaded.
    """
    directory.mkdir(parents=True, exist_ok=True)
    wanted = {int(row["player_id"]): row["image_url"] for row in rows}
    for path in directory.glob("*.commons"):  # no longer in photos.csv, so with no credit
        if path.stem.isdigit() and int(path.stem) not in wanted:
            path.unlink()

    downloaded = read_downloaded(directory)
    pending = [(player_id, url) for player_id, url in wanted.items()
               if not (directory / f"{player_id}.img").exists()
               and not (downloaded.get(player_id) == url and (directory / f"{player_id}.commons").exists())]

    for player_id, _ in pending:  # an old photo must not be shown with the credit of the new one
        (directory / f"{player_id}.commons").unlink(missing_ok=True)

    failed = 0
    for count, (player_id, url) in enumerate(pending, 1):
        try:
            image = fetch(url)
        except (OSError, ValueError, http.client.HTTPException) as error:
            failed += 1
            print(f"{player_id}: {error!r}: {url}", flush=True)
            time.sleep(pause)
            continue

        path = directory / f"{player_id}.commons"
        partial = path.with_suffix(".partial")
        partial.write_bytes(image)
        os.replace(partial, path)
        with open(directory / DOWNLOADED, "a", encoding="utf-8") as f:
            f.write(f"{player_id} {url}\n")

        if count % 100 == 0:
            print(f"{count} of {len(pending)}", flush=True)
        time.sleep(pause)

    return len(pending) - failed, failed


def main():
    parser = argparse.ArgumentParser(description="Fills player_photo, or downloads its photos.")
    load.add_output_arguments(parser)
    parser.add_argument("--download", type=Path, metavar="DIR", help="download the photos to DIR instead of loading the table")
    args = parser.parse_args()

    rows = load.read_csv(PHOTOS_FILE)
    if args.download:
        done, failed = download(rows, args.download)
        print(f"{done} photos downloaded, {failed} failed")
        raise SystemExit(1 if failed else 0)

    load.run(load.to_sql("player_photo", COLUMNS, [[row[column] for column in COLUMNS] for row in rows]), args)
    if not args.stdout:
        print(f"player_photo: {len(rows)} players")


if __name__ == "__main__":
    main()
