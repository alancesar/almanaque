-- Manual review of substitutions FIFA sent without a player (issue #64), on a
-- database created before match_substitution_review existed.
--
-- The substitutions with a NULL player_on_id move to the review table (they
-- are listed in the admin's "Revisão" tab), then both columns become NOT NULL.
-- backend/docs/historical-missing-substitutions.md lists the 8 known ones and
-- who came on in each.
BEGIN;

CREATE TABLE match_substitution_review (
    match_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    season_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_off_id bigint,
    player_on_id bigint,
    minute text NOT NULL DEFAULT '',
    period text NOT NULL DEFAULT '',
    reason text NOT NULL DEFAULT '',
    substitute_position text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT match_substitution_review_pkey PRIMARY KEY (match_id, team_id, sequence),
    CONSTRAINT match_substitution_review_incomplete CHECK (player_off_id IS NULL OR player_on_id IS NULL)
);
ALTER TABLE match_substitution_review ADD CONSTRAINT fk_match_substitution_review_match
    FOREIGN KEY (match_id) REFERENCES match (match_id);
ALTER TABLE match_substitution_review ADD CONSTRAINT fk_match_substitution_review_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE match_substitution_review ADD CONSTRAINT fk_match_substitution_review_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE match_substitution_review ADD CONSTRAINT fk_match_substitution_review_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE match_substitution_review ADD CONSTRAINT fk_match_substitution_review_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE match_substitution_review ADD CONSTRAINT fk_match_substitution_review_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);
ALTER TABLE match_substitution_review ADD CONSTRAINT fk_match_substitution_review_player_off
    FOREIGN KEY (player_off_id) REFERENCES player (player_id);
ALTER TABLE match_substitution_review ADD CONSTRAINT fk_match_substitution_review_player_on
    FOREIGN KEY (player_on_id) REFERENCES player (player_id);

INSERT INTO match_substitution_review (
    match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
    player_off_id, player_on_id, minute, period, reason, substitute_position
)
SELECT match_id, competition_id, season_id, stage_id, group_id, team_id, sequence,
       player_off_id, player_on_id, minute, period, reason, substitute_position
FROM match_substitution
WHERE player_on_id IS NULL;

DELETE FROM match_substitution WHERE player_on_id IS NULL;

ALTER TABLE match_substitution ALTER COLUMN player_on_id SET NOT NULL;

COMMIT;
