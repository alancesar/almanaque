-- One-off historical research patch, not a schema migration.
--
-- FIFA's `IdPlayerOn` was empty for these 8 substitutions, so
-- `match_substitution.player_on_id` is NULL rather than the old fake `0`
-- (see TODO.md). Incoming players were identified by cross-referencing the
-- Fjelstul World Cup Database (data/worldcup.db) against this project's own
-- `match_player` rosters — each incoming player below appears with
-- status = 'Sub' for the exact match/team in `match_player`.
--
-- England 3-2 Cameroon (1990 WC, QF): Emmanuel MABOANG (168120) off, 46' -> Roger MILLA (79318) on
UPDATE match_substitution
SET player_on_id = 79318
WHERE match_id = 103 AND team_id = 43849 AND sequence = 0;

-- Germany FR 1-1 Colombia (1990 WC): Uwe BEIN (174385) off, 46' -> Pierre LITTBARSKI (174711) on
UPDATE match_substitution
SET player_on_id = 174711
WHERE match_id = 114 AND team_id = 44023 AND sequence = 0;

-- Belgium 1-0 El Salvador (1982 WC): Guy VANDERSMISSEN (59444) off, 45'+1' -> Francois VAN DER ELST (69418) on
UPDATE match_substitution
SET player_on_id = 69418
WHERE match_id = 774 AND team_id = 43935 AND sequence = 0;

-- Germany FR 2-1 Spain (1982 WC): Karl-Heinz RUMMENIGGE (44587) off, 46' -> Uwe REINDERS (56785) on
UPDATE match_substitution
SET player_on_id = 56785
WHERE match_id = 900 AND team_id = 44023 AND sequence = 0;

-- Soviet Union 2-0 El Salvador (1970 WC): Anatoli PUZACH (56496) off, 46' -> Gennadi YEVRYUZHIKHIN (181439) on
UPDATE match_substitution
SET player_on_id = 181439
WHERE match_id = 1823 AND team_id = 44026 AND sequence = 0;

-- Italy 0-0 Israel (1970 WC): Angelo DOMENGHINI (174505) off, 46' -> Gianni RIVERA (44571) on
UPDATE match_substitution
SET player_on_id = 44571
WHERE match_id = 1877 AND team_id = 43954 AND sequence = 0;

-- Netherlands 4-0 Argentina (1974 WC): Rene HOUSEMAN (174617) off, 45' -> Mario KEMPES (174658) on
UPDATE match_substitution
SET player_on_id = 174658
WHERE match_id = 1948 AND team_id = 43922 AND sequence = 0;

-- Netherlands 0-0 Peru (1978 WC): Rene VAN DE KERKHOF (44714) off, 46' -> Johnny REP (44560) on
UPDATE match_substitution
SET player_on_id = 44560
WHERE match_id = 2394 AND team_id = 43960 AND sequence = 0;
