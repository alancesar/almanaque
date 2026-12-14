-- Player 58666 (referenced by match_player/match_goal for match 1150,
-- Brazil 6-5 Poland, 1938-06-05) is missing from the squad endpoint this
-- client ingests (GET /teams/squads/all/{competition}/{season}) — Poland's
-- 1938 squad list omits him even though FIFA's own /players/{idPlayer}
-- endpoint has him. This inserts his real data directly so the FK is
-- satisfied without a placeholder.
INSERT INTO player (player_id, name, short_name, birth_date, weight, height, created_at, updated_at)
VALUES (58666, 'Fryedryk SZERFKE', 'Fryedryk SZERFKE', '1909-09-07', 0, 0, now(), now());
