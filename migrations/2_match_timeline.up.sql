-- Penalties and real assists from FIFA's match timeline (GET /timelines/{idMatch}),
-- which match details (GET /live/football/{idMatch}) leave out. Filled by a
-- consumer group of its own, in parallel with match details, so neither table
-- references match_goal: the read side joins a match_assist to its goal on
-- (match_id, player_id = scorer_id, period, minute).

-- One row per penalty kick, in play or in a shootout. sequence is the kick
-- order within the match; goalkeeper_id is NULL when FIFA never recorded who
-- faced the kick (matches from before the 2000s). shootout_score_* is the
-- shootout score right after the kick, 0-0 for kicks taken in play.
CREATE TABLE match_penalty (
    match_id bigint NOT NULL,
    competition_id bigint,
    season_id bigint,
    stage_id bigint,
    group_id bigint,
    team_id bigint NOT NULL,
    event_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_id bigint,
    goalkeeper_id bigint,
    outcome text,
    minute text,
    period text,
    shootout_score_home bigint,
    shootout_score_away bigint
);

ALTER TABLE match_penalty ADD CONSTRAINT match_penalty_pkey PRIMARY KEY (match_id, event_id);

-- One row per assisted goal. event_id, scorer_id, minute and period are the
-- goal's.
CREATE TABLE match_assist (
    match_id bigint NOT NULL,
    competition_id bigint,
    season_id bigint,
    stage_id bigint,
    group_id bigint,
    team_id bigint NOT NULL,
    event_id bigint NOT NULL,
    scorer_id bigint,
    assist_player_id bigint,
    minute text,
    period text
);

ALTER TABLE match_assist ADD CONSTRAINT match_assist_pkey PRIMARY KEY (match_id, event_id);

ALTER TABLE match_penalty ADD CONSTRAINT fk_match_penalty_match
    FOREIGN KEY (match_id) REFERENCES match (match_id);
ALTER TABLE match_penalty ADD CONSTRAINT fk_match_penalty_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE match_penalty ADD CONSTRAINT fk_match_penalty_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE match_penalty ADD CONSTRAINT fk_match_penalty_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE match_penalty ADD CONSTRAINT fk_match_penalty_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE match_penalty ADD CONSTRAINT fk_match_penalty_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);
ALTER TABLE match_penalty ADD CONSTRAINT fk_match_penalty_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);
ALTER TABLE match_penalty ADD CONSTRAINT fk_match_penalty_goalkeeper
    FOREIGN KEY (goalkeeper_id) REFERENCES player (player_id);

ALTER TABLE match_assist ADD CONSTRAINT fk_match_assist_match
    FOREIGN KEY (match_id) REFERENCES match (match_id);
ALTER TABLE match_assist ADD CONSTRAINT fk_match_assist_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE match_assist ADD CONSTRAINT fk_match_assist_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE match_assist ADD CONSTRAINT fk_match_assist_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE match_assist ADD CONSTRAINT fk_match_assist_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE match_assist ADD CONSTRAINT fk_match_assist_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);
ALTER TABLE match_assist ADD CONSTRAINT fk_match_assist_scorer
    FOREIGN KEY (scorer_id) REFERENCES player (player_id);
ALTER TABLE match_assist ADD CONSTRAINT fk_match_assist_assist_player
    FOREIGN KEY (assist_player_id) REFERENCES player (player_id);
