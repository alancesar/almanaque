# To-Do's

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

- [ ] Frontend: match lineup on 2026 matches, where FIFA sends no
      `LineupX`/`LineupY`. Today each line (GK, DEF, MID, FWD) is one row,
      spread evenly. Consider deriving the shape from `tactics` (e.g.
      `4-1-2-3`) so the pitch matches the formation.
