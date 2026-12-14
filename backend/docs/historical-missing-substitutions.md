# Substitutions FIFA sent without a player

FIFA's `IdPlayerOn` is empty for some substitutions in old World Cup matches (1970, 1974, 1978, 1982 and 1990).
`IdPlayerOff` has never been empty, but it is handled the same way. A substitution needs both players, so the
ingestion does not store one that lacks either: it parks it in `match_substitution_review` and the admin names the
missing player in the **Revisão** tab (`GET/PUT /api/admin/substitution-reviews`). Until then the substitution is
absent from the public match. Once named, the row moves to `match_substitution`, and ingesting the match again does not
put it back in review.

The tab offers only the players of the team's squad in that match (`match_player`): for the incoming player, the
bench players no other substitution of the team used; for the outgoing one, anyone no other substitution took off.

## The 8 known cases

The incoming players below were found by cross-referencing the [Fjelstul World Cup Database](https://github.com/jfjelstul/worldcup)
with this project's own `match_player` rosters: each one appears with status `Sub` for that exact match and team.
In the **Revisão** tab, find the row by match and minute and pick the player in the last column. Every one is the
team's first substitution (`sequence` 0).

| Match ID | World Cup | Match | Team ID | Minute | Went off | Came on (pick this one) |
|---------:|-----------|-------|--------:|--------|----------|-------------------------|
| 103  | 1990, quarter-final | England 3-2 Cameroon      | 43849 | 46'    | Emmanuel MABOANG (168120)      | **Roger MILLA (79318)** |
| 114  | 1990                | Germany FR 1-1 Colombia   | 44023 | 46'    | Uwe BEIN (174385)              | **Pierre LITTBARSKI (174711)** |
| 774  | 1982                | Belgium 1-0 El Salvador   | 43935 | 45'+1' | Guy VANDERSMISSEN (59444)      | **Francois VAN DER ELST (69418)** |
| 900  | 1982                | Germany FR 2-1 Spain      | 44023 | 46'    | Karl-Heinz RUMMENIGGE (44587)  | **Uwe REINDERS (56785)** |
| 1823 | 1970                | Soviet Union 2-0 El Salvador | 44026 | 46' | Anatoli PUZACH (56496)         | **Gennadi YEVRYUZHIKHIN (181439)** |
| 1877 | 1970                | Italy 0-0 Israel          | 43954 | 46'    | Angelo DOMENGHINI (174505)     | **Gianni RIVERA (44571)** |
| 1948 | 1974                | Netherlands 4-0 Argentina | 43922 | 45'    | Rene HOUSEMAN (174617)         | **Mario KEMPES (174658)** |
| 2394 | 1978                | Netherlands 0-0 Peru      | 43960 | 46'    | Rene VAN DE KERKHOF (44714)    | **Johnny REP (44560)** |

The match and team IDs are the ones the original SQL patch used; the minute and the player on the left come from the
same patch, so a row whose minute or outgoing player differs is not the one to fill.

## Existing databases

`patches/match_substitution_review.sql` creates the review table, moves the rows with a `NULL` `player_on_id` into it
(the 8 above, on a database ingested before this change) and then makes `match_substitution.player_on_id` `NOT NULL`.
After running it, open the **Revisão** tab and name the 8 players.
