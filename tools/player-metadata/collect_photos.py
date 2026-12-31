#!/usr/bin/env python3
"""Writes photos.csv: the Wikimedia Commons photo of each player, with its credit.

The photo is the image (P18) of the player's Wikidata item, given in wikipedia.csv.
Needs only Python 3 and takes about ten minutes. See README.md.
"""

import csv
import html
import re
import time
import urllib.parse
from collections import defaultdict
from pathlib import Path

import collect
import names

PHOTOS_FILE = Path(__file__).with_name("photos.csv")
EXCLUDED_FILE = Path(__file__).with_name("photos_excluded.txt")
FIELDS = ("image_url", "source_url", "author", "license", "license_url")

WIKIDATA_URL = "https://www.wikidata.org/w/api.php"
FILE_PAGE = "https://commons.wikimedia.org/wiki/File:"
WIDTH = 500  # one of the sizes Commons keeps ready; the page shows at most 152 px
MAX_AUTHOR = 200  # a few authors write a paragraph; the file's page has it in full

# Licences that allow a photo to be shown with no author named.
NO_AUTHOR_NEEDED = {"Public domain", "CC0", "No restrictions", "Copyrighted free use"}


def batches(values):
    values = sorted(set(values))
    for start in range(0, len(values), collect.BATCH):
        print(f"{start} of {len(values)}", flush=True)
        yield values[start:start + collect.BATCH]
        time.sleep(1)


def image(entity):
    """The file name in P18, the preferred one when there are many, or ""."""
    claims = [c for c in entity.get("claims", {}).get("P18", []) if c["rank"] != "deprecated" and "datavalue" in c["mainsnak"]]
    claims.sort(key=lambda c: c["rank"] != "preferred")

    return claims[0]["mainsnak"]["datavalue"]["value"] if claims else ""


def plain(value):
    """The text of a credit field, which comes as HTML."""
    value = re.sub(r'<span style="display: ?none;?">.*?</span>', "", value, flags=re.DOTALL)
    value = html.unescape(re.sub(r"<[^>]+>", " ", value))
    value = re.sub(r"\(\s*(talk|discussion|page does not exist)\s*\)", "", value)

    return re.sub(r" ([,.;:)])", r"\1", " ".join(value.split())).strip(" ,;")


def author(fields):
    """Who to credit: the wording the author asks for, or the author's name. "" when unknown."""
    name = plain(fields.get("Attribution", "")) or plain(fields.get("Artist", ""))
    assumed = re.match(r"No machine-readable author provided\. (.+?) assumed", name)
    name = assumed[1] if assumed else name
    if re.fullmatch(r"(unknown|anonymous)( author| photographer)?\.?", name, re.IGNORECASE):
        return ""

    return name if len(name) <= MAX_AUTHOR else name[:MAX_AUTHOR].rsplit(" ", 1)[0] + "…"


def read_photo(file, page):
    """(image_url, source_url, author, license, license_url) of the file, or why it cannot be used."""
    if "imageinfo" not in page:
        return None, "no such file"

    info = page["imageinfo"][0]
    fields = {key: str(field["value"]) for key, field in info.get("extmetadata", {}).items()}
    if page.get("imagerepository") != "shared" or not fields.get("LicenseShortName") or fields.get("NonFree"):
        return None, "not under a free license"

    name, license_name = author(fields), fields["LicenseShortName"]
    if not name and license_name not in NO_AUTHOR_NEEDED:
        return None, "no author to credit"

    source = FILE_PAGE + urllib.parse.quote(file.replace(" ", "_"))

    return (info["thumburl"].split("?")[0], source, name, license_name, fields.get("LicenseUrl", "")), None


def of_one_player(files, items, excluded):
    """Drops the excluded files and those that show more than one player, who share the file.

    Two FIFA IDs with the same item are one player.
    """
    owners = defaultdict(set)
    for player_id, file in files.items():
        owners[file].add(items[player_id])

    return {player_id: file for player_id, file in files.items() if file not in excluded and len(owners[file]) == 1}


def main():
    items = {int(r["player_id"]): r["wikidata_id"] for r in names.read_csv(names.WIKIPEDIA_FILE) if r["wikidata_id"]}
    entities = {}
    for batch in batches(items.values()):
        entities.update(collect.ask({
            "action": "wbgetentities", "props": "claims", "ids": "|".join(batch),
            "maxlag": 3600,  # Wikidata's lag includes its query service, which this does not use
        }, WIKIDATA_URL)["entities"])

    files = {player_id: image(entities[item]) for player_id, item in items.items()}
    files = {player_id: file for player_id, file in files.items() if file}
    excluded = set(EXCLUDED_FILE.read_text(encoding="utf-8").splitlines())
    single = of_one_player(files, items, excluded)

    found = {}
    for batch in batches(single.values()):
        answer = collect.ask({
            "action": "query", "prop": "imageinfo", "iiprop": "url|extmetadata", "iiurlwidth": WIDTH,
            "iiextmetadatafilter": "Artist|Attribution|LicenseShortName|LicenseUrl|NonFree",
            "titles": "|".join("File:" + file for file in batch)})["query"]
        page = collect.pages_by_title(answer)
        found.update((file, read_photo(file, page("File:" + file))) for file in batch)

    with open(PHOTOS_FILE, "w", newline="", encoding="utf-8") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(("player_id", *FIELDS))
        writer.writerows((player_id, *found[file][0]) for player_id, file in sorted(single.items()) if found[file][0])

    for file, (photo, reason) in sorted(found.items()):
        if not photo:
            print(f"left out {file}: {reason}")
    print(f"{PHOTOS_FILE.name}: {sum(bool(found[f][0]) for f in single.values())} of {len(files)} players with an image")


if __name__ == "__main__":
    main()
