# To-Do's

- [ ] Find the player `58666`

- [ ] Players FIFA lists but `player` does not have. `FetchTopScorers` failed
      for the 2026 World Cup (`fk_season_top_scorer_player`, parked in
      `failed_event`) because `/topseasonplayerstatistics/season/285023/topscorers`
      returns all 1295 players of the tournament, and 2 of them are not in
      `player` (players come from the squads endpoint, which can lag or omit
      people, like `58666` above). Worked around by storing only players with
      goals > 0 — all 178 scorers of 2026 are present — so the problem is only
      hidden: a scorer missing from the squads would fail the whole season's
      insert again. Decided: when a scorer is not in `player`, fetch it from
      `GET /players/{idPlayer}` (needs a `Client.GetPlayer`) and save it
      before the top scorers. The same fallback could resolve `58666` and
      other players referenced by match details but missing from the squads.

- [x] Find the incoming player for these 8 substitutions (FIFA's
      `IdPlayerOn` was empty for all of them — `match_substitution
      .player_on_id` is now `NULL` rather than the old fake `0`). Identified
      by cross-referencing the Fjelstul World Cup Database (`data/worldcup.db`)
      against this project's own `match_player` rosters, then patched via
      `backend/migrations/historical_missing_substitution_incoming_players.sql`
      (run manually against local dev, not a golang-migrate migration).

  | match_id | date       | match (home-away, score)                | team         | player off (out)              | minute | period     |
  |----------|------------|------------------------------------------|--------------|--------------------------------|--------|------------|
  | 103      | 1990-07-01 | England 3-2 Cameroon (1990 World Cup)     | Cameroon     | Emmanuel MABOANG (168120)      | 46'    | SecondHalf |
  | 114      | 1990-06-19 | Germany FR 1-1 Colombia (1990 World Cup)  | Germany FR   | Uwe BEIN (174385)              | 46'    | SecondHalf |
  | 774      | 1982-06-19 | Belgium 1-0 El Salvador (1982 World Cup)  | Belgium      | Guy VANDERSMISSEN (59444)      | 45'+1' | HalfTime   |
  | 900      | 1982-07-02 | Germany FR 2-1 Spain (1982 World Cup)     | Germany FR   | Karl-Heinz RUMMENIGGE (44587)  | 46'    | SecondHalf |
  | 1823     | 1970-06-10 | Soviet Union 2-0 El Salvador (1970 World Cup) | Soviet Union | Anatoli PUZACH (56496)      | 46'    | SecondHalf |
  | 1877     | 1970-06-11 | Italy 0-0 Israel (1970 World Cup)         | Italy        | Angelo DOMENGHINI (174505)     | 46'    | SecondHalf |
  | 1948     | 1974-06-26 | Netherlands 4-0 Argentina (1974 World Cup) | Argentina    | Rene HOUSEMAN (174617)         | 45'    | HalfTime   |
  | 2394     | 1978-06-07 | Netherlands 0-0 Peru (1978 World Cup)     | Netherlands  | Rene VAN DE KERKHOF (44714)    | 46'    | SecondHalf |

- [ ] Make `match_substitution.player_on_id` `NOT NULL`. Currently safe (all
      1068 ingested World Cup matches have it populated), but FIFA's
      `IdPlayerOn` omission is a systemic quirk of old matches, not limited
      to the 8 found above — if the producer's scope ever expands past
      competition `17`, or old matches get re-synced, ingestion could hit an
      unknown incoming player again. Also tighten `player_off_id`, which is
      still a bare `uint` mapped via `stringToUint("")` -> `0`: FIFA has
      never actually omitted `IdPlayerOff` (all 1068 matches have it, min
      value 2188, no zeros), but the same collapse-to-fake-`0` path exists,
      and today it would just hard-fail the insert on the FK constraint
      instead of falling back. Before adding either constraint, give
      ingestion a fallback: when `IdPlayerOn`/`IdPlayerOff` is empty, write
      the known half of the substitution (match/team/sequence/whichever
      player ID is known) to a side table for manual research instead of
      failing the insert, the same way the 8 above were resolved by hand.