# To-Do's

- [ ] Find the player `58666`

- [x] Find the incoming player for these 8 substitutions (FIFA's
      `IdPlayerOn` was empty for all of them — `match_substitution
      .player_on_id` is now `NULL` rather than the old fake `0`). Identified
      by cross-referencing the Fjelstul World Cup Database (`data/worldcup.db`)
      against this project's own `match_player` rosters, then patched via
      `migrations/historical_missing_substitution_incoming_players.sql`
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