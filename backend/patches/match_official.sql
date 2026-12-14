-- Match officials from /live/football/{id} (issue #48) on a database created before the table existed.
-- Stored matches are not refetched (HasMatchDetails), so their officials stay empty until
-- their match_player rows are deleted and the details are fetched again.
CREATE TABLE match_official (
    match_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    season_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    official_id bigint NOT NULL,
    official_type text NOT NULL DEFAULT '',
    name text NOT NULL DEFAULT '',
    short_name text NOT NULL DEFAULT '',
    country_code text NOT NULL DEFAULT '',
    CONSTRAINT match_official_pkey PRIMARY KEY (match_id, official_id, official_type)
);
ALTER TABLE match_official ADD CONSTRAINT fk_match_official_match
    FOREIGN KEY (match_id) REFERENCES match (match_id);
ALTER TABLE match_official ADD CONSTRAINT fk_match_official_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE match_official ADD CONSTRAINT fk_match_official_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE match_official ADD CONSTRAINT fk_match_official_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE match_official ADD CONSTRAINT fk_match_official_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
