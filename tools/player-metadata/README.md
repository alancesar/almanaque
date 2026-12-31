# Player metadata

Fills the `player_metadata` table (`backend/migrations/03_player_metadata.sql`)
with the names of the [Fjelstul World Cup Database](https://www.github.com/jfjelstul/worldcup)
and, from [Wikipedia](https://en.wikipedia.org), the full names and the names of
who only played in 2023 or 2026, which that database does not cover.
It is separate from the application: Python 3 and `psql`, no packages.

```bash
python3 tools/player-metadata/load.py                       # the local compose database
python3 tools/player-metadata/load.py --psql "psql $DSN"    # any other
python3 tools/player-metadata/load.py --stdout > load.sql   # only the SQL
```

The table has to exist. `docker compose up` creates it with a new database; on any
other, create it first:

```bash
psql "$DSN" -v ON_ERROR_STOP=1 -f backend/migrations/03_player_metadata.sql
```

The load replaces all of its rows in one transaction, so
it can run again at any time and a failure changes nothing. Edit the CSV, not the
table: the next load would undo a manual change.

- **`player_ids.csv`** — who each FIFA player (`player_id`) is in the sources.
  10,363 have a `fjelstul_id`: players of the men's World Cups of 1930–2022 and the
  women's of 1991–2019, matched by team, edition, shirt number, birth date and
  name. Where those disagree, as they often do up to 1950, the match was confirmed
  by the FIFA player ID that Wikidata records (P1469) or by the player's page. Five
  Fjelstul IDs appear twice: FIFA gave those players two IDs.
  - `wikipedia_title` names the other 1,381, most of whom played only in 2023 or
    2026. Next to a `fjelstul_id`, it replaces the source's link, which is out of
    date for 161 players.
  - `wikidata_id` is given only for the 112 whose item cannot be read from an
    English page, mostly because they have none.
  - Vlastimir Petković (Yugoslavia 1930, 314360) has only his name, since he has no
    page. The sources list a Marković in his place, who is someone else.
  - José Flores (Peru 1930, 49485) is Juan Alfonso Valle: FIFA's old site had Valle in
    that squad, and no other source knows a Flores.
- **`wikipedia.csv`** — each player's Wikidata item and full name. `collect.py`
  writes it, so a manual change is lost the next time that script runs.
- **`collect.py`** — reads the pages. Run it only to update `wikipedia.csv`, and
  review the diff: it takes about ten minutes because Wikipedia limits the
  requests. It leaves out, and lists, the pages that are missing, are not of a
  person or are of someone born more than five years apart. That last check needs a
  `fjelstul_id`, where the birth date comes from. A `wikidata_id` in
  `player_ids.csv` skips the checks.
- **`load.py`** — downloads the source's SQLite file at a pinned commit, checks its
  hash, joins it with the two CSVs and sends the result to `psql`. The short name
  is the family name, or the given and family names when a teammate has the same
  family name. It is empty, which keeps FIFA's, for who is not in that database.

## Adding a field

1. Add the column to `backend/migrations/03_player_metadata.sql`.
2. Add it to `COLUMNS` in `load.py`, with the expression that reads it. The
   `players` table of the source also has `birth_date`, `list_tournaments` and
   `player_wikipedia_link`, among others.
3. Run the load.

## Tests

```bash
cd tools/player-metadata && python3 -m unittest
```

## License

The source is © 2023 Joshua C. Fjelstul, Ph.D., under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/legalcode).
`player_ids.csv` and the rows loaded with it derive from the source and are under
the same license. Changes: only the player names and IDs are used, given and
family name are joined, and each player is matched to FIFA's ID.

`wikipedia.csv` and the `wikipedia_title` column come from Wikipedia, whose text is
also under CC BY-SA 4.0. Wikidata's item IDs are in the public domain.
