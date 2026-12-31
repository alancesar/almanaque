# Player metadata

Fills the `player_metadata` table (`backend/migrations/03_player_metadata.sql`)
with the names of the [Fjelstul World Cup Database](https://www.github.com/jfjelstul/worldcup).
It is separate from the application: Python 3 and `psql`, no packages.

```bash
python3 tools/player-metadata/load.py                       # the local compose database
python3 tools/player-metadata/load.py --psql "psql $DSN"    # any other
python3 tools/player-metadata/load.py --stdout > load.sql   # only the SQL
```

The table has to exist. The load replaces all of its rows in one transaction, so
it can run again at any time and a failure changes nothing. Edit the CSV, not the
table: the next load would undo a manual change.

- **`player_ids.csv`** — which Fjelstul player (`fjelstul_id`) each FIFA player
  (`player_id`) is: 10,113 players of the men's World Cups of 1930–2022 and the
  women's of 1991–2019, matched by team, edition, shirt number, birth date and
  name. 242 doubtful matches are left out. Five Fjelstul IDs appear twice: FIFA
  gave those players two IDs.
- **`load.py`** — downloads the source's SQLite file at a pinned commit, checks its
  hash, joins it with the CSV and sends the result to `psql`. The short name
  is the family name, or the full name when a teammate has the same family name.

## Adding a field

1. Add the column to `backend/migrations/03_player_metadata.sql`, and to existing
   databases with an `ALTER TABLE`.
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
