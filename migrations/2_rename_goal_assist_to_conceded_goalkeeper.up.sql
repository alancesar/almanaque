-- FIFA's IdAssistPlayer on a goal is the goalkeeper who conceded it in 2022
-- (null in 2026), not an assist. Real assists live in match_assist.
ALTER TABLE match_goal RENAME COLUMN assist_player_id TO conceded_goalkeeper_id;
ALTER TABLE match_goal RENAME CONSTRAINT fk_match_goal_assist_player TO fk_match_goal_conceded_goalkeeper;
