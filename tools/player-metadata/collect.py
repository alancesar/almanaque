#!/usr/bin/env python3
"""Writes wikipedia.csv: the Wikidata item and the full name of each player.

The pages come from the links of the Fjelstul World Cup Database, or from
player_ids.csv for whoever has no link there. An item given in player_ids.csv is
kept as it is. Needs only Python 3 and takes about ten minutes: Wikipedia limits
how often an address can ask. See README.md.
"""

import argparse
import csv
import html
import json
import re
import sqlite3
import tempfile
import time
import unicodedata
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

import names

API_URL = "https://en.wikipedia.org/w/api.php"
USER_AGENT = "almanaque-player-metadata/1.0"
BATCH = 50  # the most titles the API takes at once
PERSON_INFOBOX = re.compile(r"\{\{\s*infobox\s+(football|soccer|person|sportsperson|officeholder|cricketer)", re.IGNORECASE)
MAX_YEARS_APART = 5  # the sources disagree on many birth years; further apart, the page is of someone else


def linked_title(link):
    """The page title in a Wikipedia URL, "" when it is not one ("not available")."""
    _, found, title = link.partition("/wiki/")

    return urllib.parse.unquote(title).split("#")[0].replace("_", " ") if found else ""


def read_players(source, ids_file):
    """What is known of each player: {player_id: (title, birth_date, wikidata_id)}."""
    links = {r[0]: (linked_title(r[1]), r[2]) for r in source.execute(
        "SELECT player_id, player_wikipedia_link, birth_date FROM players")}

    players = {}
    for row in names.read_csv(ids_file):
        title, birth_date = links.get(row["fjelstul_id"], ("", ""))
        title = row["wikipedia_title"] or title
        if title or row["wikidata_id"]:
            players[int(row["player_id"])] = (title, birth_date, row["wikidata_id"])

    return players


def ask(params, url=API_URL):
    """The API's answer, waiting for as long as it asks to."""
    body = urllib.parse.urlencode({"format": "json", "formatversion": 2, "maxlag": 5, **params}).encode()
    request = urllib.request.Request(url, data=body, headers={"User-Agent": USER_AGENT})

    for _ in range(10):
        try:
            with urllib.request.urlopen(request, timeout=60) as response:
                answer = json.load(response)
        except urllib.error.HTTPError as error:
            if error.code not in (429, 503):
                raise
            wait = error.headers.get("Retry-After") or ""
            time.sleep(int(wait) + 1 if wait.isdigit() else 30)
            continue
        except OSError:  # no answer in time, or a dropped connection
            time.sleep(5)
            continue
        if "error" not in answer:
            return answer
        if answer["error"]["code"] != "maxlag":
            raise SystemExit(f"Wikipedia: {answer['error']['info']}")
        time.sleep(5)

    raise SystemExit("Wikipedia keeps refusing the requests: try again later")


def fetch(titles):
    """The lead section of each page, as the API answers it."""
    return ask({"action": "query", "redirects": 1, "prop": "revisions|pageprops", "rvprop": "content", "rvslots": "main",
                "rvsection": 0, "ppprop": "wikibase_item", "titles": "|".join(titles)})["query"]


def pages_by_title(answer):
    """Follows the renames and redirects from each title asked for to its page."""
    pages = {p["title"]: p for p in answer["pages"]}
    moved = {r["from"]: r["to"] for key in ("normalized", "redirects") for r in answer.get(key, [])}

    def page(title):
        for _ in range(3):
            title = moved.get(title, title)
        return pages.get(title, {})

    return page


def infobox_field(wikitext, name):
    match = re.search(rf"^[ \t]*\|?[ \t]*{name}[ \t]*=[ \t]*([^\n]*)", wikitext, re.IGNORECASE | re.MULTILINE)

    return match[1].strip() if match else ""


def clean(value):
    """The name in an infobox value, without references, markup or notes in parentheses.

    Empty when what is left is not one name in the Latin alphabet: "Béla Dezső / Adalbert Deșu".
    """
    value = re.sub(r"<!--.*?(-->|$)", "", value)
    value = re.sub(r"<ref[^>]*/>|<ref.*?(</ref>|$)", "", value, flags=re.IGNORECASE)
    value = re.sub(r"\[\[(?:[^\]|]*\|)?([^\]]*)\]\]", r"\1", value)
    value = re.sub(r"\{\{\s*(?:nowrap|nobold|small|lang\|[^|}]*)\|([^{}|]*)\}\}", r"\1", value, flags=re.IGNORECASE)
    value = re.sub(r"\{\{.*?(\}\}|$)", "", value)
    value = re.sub(r"<[^>]*>|'{2,}", " ", value).split("|")[0]
    value = re.sub(r"[(\[].*?([)\]]|$)|[{}]", "", html.unescape(value))
    value = " ".join(value.split()).strip(" ,;")
    foreign = any(c.isalpha() and not unicodedata.name(c, "").startswith(("LATIN", "MODIFIER")) for c in value)

    return "" if foreign or re.search(r"[/:\d]| - ", value) else value


def full_name(wikitext, title):
    """The infobox's full name, or its birth name when that keeps the surname.

    Another surname in the birth name is one the player no longer uses.
    """
    name = clean(infobox_field(wikitext, "full[_ ]?name"))
    if name:
        return name

    name = clean(infobox_field(wikitext, "birth[_ ]?name"))
    known_as = re.sub(r" \(.*", "", title).split()

    return name if len(known_as) == 1 or known_as[-1] in name.split() else ""


def birth_year(wikitext):
    match = re.search(r"\b(1[89]\d\d|20\d\d)\b", re.sub(r"<ref.*", "", infobox_field(wikitext, "birth[_ ]?date")))

    return int(match[1]) if match else None


def read_page(page, birth_date, known_item=""):
    """(wikidata_id, full_name) of the page, or why it is not the player's.

    With a known item, the page only gives the full name, and only if it is that item's.
    """
    item = page.get("pageprops", {}).get("wikibase_item", "")
    if known_item and ("revisions" not in page or item != known_item):
        return (known_item, ""), None

    if "revisions" not in page:
        return None, "no such page"

    wikitext = page["revisions"][0]["slots"]["main"]["content"]
    if known_item:
        return (known_item, full_name(wikitext, page["title"])), None

    if not PERSON_INFOBOX.search(wikitext):
        return None, "not the page of a person"

    year, want = birth_year(wikitext), re.match(r"\d{4}", birth_date)
    if year and want and abs(year - int(want[0])) > MAX_YEARS_APART:
        return None, f"born in {year}, not {want[0]}"

    return (item, full_name(wikitext, page["title"])), None


def collect(players):
    """The rows of wikipedia.csv and the players left out, with the reason."""
    titles = sorted({title for title, _, _ in players.values() if title})
    found = {}
    for start in range(0, len(titles), BATCH):
        batch = titles[start:start + BATCH]
        page = pages_by_title(fetch(batch))
        found.update((title, page(title)) for title in batch)
        print(f"{len(found)} of {len(titles)} pages", flush=True)
        time.sleep(1)

    rows, left_out = [], []
    for player_id, (title, birth_date, known_item) in sorted(players.items()):
        row, reason = read_page(found.get(title, {}), birth_date, known_item)
        if row:
            rows.append((player_id, *row))
        else:
            left_out.append((player_id, title, reason))

    return rows, left_out


def main():
    parser = argparse.ArgumentParser(description="Writes wikipedia.csv from the players' Wikipedia pages.")
    parser.add_argument("--sqlite", type=Path, help="use this copy of worldcup.db instead of downloading it")
    args = parser.parse_args()

    with tempfile.TemporaryDirectory() as tmp:
        source = names.open_source(args.sqlite, tmp)
        try:
            players = read_players(source, names.IDS_FILE)
        finally:
            source.close()

    rows, left_out = collect(players)
    with open(names.WIKIPEDIA_FILE, "w", newline="", encoding="utf-8") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(("player_id", "wikidata_id", "full_name"))
        writer.writerows(rows)

    for player_id, title, reason in left_out:
        print(f"left out {player_id} ({title}): {reason}")
    print(f"{names.WIKIPEDIA_FILE.name}: {len(rows)} players, {sum(bool(r[2]) for r in rows)} with a full name")


if __name__ == "__main__":
    main()
