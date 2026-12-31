#!/usr/bin/env python3
"""Fills player_metadata from the Fjelstul World Cup Database.

player_ids.csv says which Fjelstul player each FIFA player is; everything else
comes from the SQLite file, downloaded at a pinned commit. Needs only Python 3
and psql. See README.md.
"""

import argparse
import csv
import hashlib
import io
import shlex
import sqlite3
import subprocess
import sys
import tempfile
import urllib.request
from pathlib import Path

# To update the source, change the commit and the hash together.
SOURCE_COMMIT = "35a8667f518b07469182ae16d35574dd0e7a00fb"
SOURCE_URL = f"https://raw.githubusercontent.com/jfjelstul/worldcup/{SOURCE_COMMIT}/data-sqlite/worldcup.db"
SOURCE_SHA256 = "080f60bec8fde7f85f8b11d3f7a231e0af9122619a1b00920233eb9c63b0ab70"

IDS_FILE = Path(__file__).with_name("player_ids.csv")
DEFAULT_PSQL = "docker compose exec -T postgres psql -U fifa -d fifa"

# A player known by one name has the given name "not applicable".
FULL_NAME = "TRIM(CASE p.given_name WHEN 'not applicable' THEN '' ELSE p.given_name END || ' ' || p.family_name)"

# True when a teammate of any edition has the same family name.
SHARES_FAMILY_NAME = """p.player_id IN (
    SELECT s.player_id FROM squads s
    JOIN players sp ON sp.player_id = s.player_id
    JOIN squads o ON o.tournament_id = s.tournament_id AND o.team_id = s.team_id AND o.player_id <> s.player_id
    JOIN players op ON op.player_id = o.player_id AND op.family_name = sp.family_name)"""

# Column of player_metadata -> SQL over player_ids (i) and the source's players
# (p). To load a new field, add it to the table and here, for example:
#   "wikipedia_url": "NULLIF(p.player_wikipedia_link, 'not available')",
COLUMNS = {
    "player_id": "i.player_id",
    "fjelstul_id": "i.fjelstul_id",
    "name": FULL_NAME,
    # The family name, unless it would not tell teammates apart (the eight Kims of South Korea 2006).
    "short_name": f"CASE WHEN {SHARES_FAMILY_NAME} THEN {FULL_NAME} ELSE p.family_name END",
}


def download(path):
    with urllib.request.urlopen(SOURCE_URL, timeout=60) as response:
        path.write_bytes(response.read())


def verify(path):
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    if digest != SOURCE_SHA256:
        raise SystemExit(f"{path}: sha256 is {digest}, want {SOURCE_SHA256}")


def read_rows(source, ids_file):
    """Joins the ID map with the source's players, one tuple per CSV line."""
    with open(ids_file, newline="", encoding="utf-8") as f:
        ids = [(int(r["player_id"]), r["fjelstul_id"]) for r in csv.DictReader(f)]

    source.execute("CREATE TEMP TABLE player_ids (player_id INTEGER PRIMARY KEY, fjelstul_id TEXT)")
    source.executemany("INSERT INTO player_ids VALUES (?, ?)", ids)

    unknown = [r[0] for r in source.execute(
        "SELECT fjelstul_id FROM player_ids WHERE fjelstul_id NOT IN (SELECT player_id FROM players)")]
    if unknown:
        raise SystemExit(f"not in the source: {', '.join(unknown)}")

    return source.execute(
        f"SELECT {', '.join(COLUMNS.values())} FROM player_ids i "
        "JOIN players p ON p.player_id = i.fjelstul_id ORDER BY i.player_id").fetchall()


def to_sql(rows):
    """Writes the psql script that replaces the table's rows, all or nothing."""
    out = io.StringIO()
    out.write("\\set ON_ERROR_STOP on\nBEGIN;\nDELETE FROM player_metadata;\n")
    out.write(f"COPY player_metadata ({', '.join(COLUMNS)}) FROM STDIN WITH (FORMAT csv);\n")
    csv.writer(out, lineterminator="\n").writerows(rows)  # None becomes an empty field, which COPY reads as NULL
    out.write("\\.\nCOMMIT;\n")

    return out.getvalue()


def main():
    parser = argparse.ArgumentParser(description="Fills player_metadata from the Fjelstul World Cup Database.")
    parser.add_argument("--psql", default=DEFAULT_PSQL, help="command that reads the SQL (default: %(default)s)")
    parser.add_argument("--stdout", action="store_true", help="print the SQL instead of running it")
    parser.add_argument("--sqlite", type=Path, help="use this copy of worldcup.db instead of downloading it")
    args = parser.parse_args()

    with tempfile.TemporaryDirectory() as tmp:
        path = args.sqlite or Path(tmp) / "worldcup.db"
        if not args.sqlite:
            download(path)
        verify(path)

        source = sqlite3.connect(f"{path.resolve().as_uri()}?mode=ro", uri=True)
        try:
            rows = read_rows(source, IDS_FILE)
        finally:
            source.close()

    sql = to_sql(rows)
    if args.stdout:
        sys.stdout.buffer.write(sql.encode())
        return

    result = subprocess.run(shlex.split(args.psql), input=sql.encode(), check=False)
    if result.returncode != 0:
        raise SystemExit(f"psql exited with {result.returncode}: nothing was changed")

    print(f"player_metadata: {len(rows)} players")


if __name__ == "__main__":
    main()
