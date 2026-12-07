-- Full schema: tables, primary keys, and foreign keys, replacing GORM's
-- AutoMigrate entirely (see migrations/historical_0001_enum_columns_to_text.sql
-- for why enum columns are text rather than bigint).
--
-- No sequences/defaults on the primary keys: every row's ID is FIFA's own
-- ID, always supplied explicitly on insert, so there's nothing for
-- auto-increment to do.
--
-- Foreign keys are hand-written rather than left to an ORM's AutoMigrate:
-- GORM's relation-direction guesser gets the ALTER TABLE backwards whenever
-- a child's FK column shares its literal name with the parent's own PK
-- column, which is every relation in this schema (e.g. Season.CompetitionID
-- == Competition.CompetitionID). Direction and full coverage here (63
-- constraints) were verified directly against Postgres.

CREATE TABLE city (
    city_id bigint NOT NULL,
    name text,
    country_code text,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE city ADD CONSTRAINT city_pkey PRIMARY KEY (city_id);

CREATE TABLE competition (
    competition_id bigint NOT NULL,
    name text,
    gender text,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE competition ADD CONSTRAINT competition_pkey PRIMARY KEY (competition_id);

CREATE TABLE confederation (
    confederation_code text NOT NULL,
    name text,
    acronym text,
    country_code text,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE confederation ADD CONSTRAINT confederation_pkey PRIMARY KEY (confederation_code);

CREATE TABLE country (
    country_code text NOT NULL,
    name text,
    alias text,
    iso2_code text,
    iso3_code text,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE country ADD CONSTRAINT country_pkey PRIMARY KEY (country_code);

CREATE TABLE failed_event (
    event_id text NOT NULL,
    event_type text,
    payload text,
    reason text,
    created_at timestamp with time zone
);

ALTER TABLE failed_event ADD CONSTRAINT failed_event_pkey PRIMARY KEY (event_id);

CREATE TABLE "group" (
    group_id bigint NOT NULL,
    season_id bigint,
    competition_id bigint,
    stage_id bigint,
    name text,
    start_date timestamp with time zone,
    end_date timestamp with time zone,
    "order" bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE "group" ADD CONSTRAINT group_pkey PRIMARY KEY (group_id);

CREATE TABLE player (
    player_id bigint NOT NULL,
    name text,
    short_name text,
    birth_date timestamp with time zone,
    weight numeric,
    height numeric,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE player ADD CONSTRAINT player_pkey PRIMARY KEY (player_id);

CREATE TABLE referee (
    referee_id bigint NOT NULL,
    association_code text,
    name text,
    country_code text,
    birth_date timestamp with time zone,
    role text,
    height bigint,
    weight bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE referee ADD CONSTRAINT referee_pkey PRIMARY KEY (referee_id);

CREATE TABLE season (
    season_id bigint NOT NULL,
    competition_id bigint,
    name text,
    abbreviation text,
    start_date timestamp with time zone,
    end_date timestamp with time zone,
    -- Filled once the season's matches are in, from FIFA's season bracket;
    -- null while the season has no winner yet.
    champion_team_id bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE season ADD CONSTRAINT season_pkey PRIMARY KEY (season_id);

CREATE TABLE stage (
    stage_id bigint NOT NULL,
    season_id bigint,
    competition_id bigint,
    name text,
    start_date timestamp with time zone,
    end_date timestamp with time zone,
    type text,
    "order" bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE stage ADD CONSTRAINT stage_pkey PRIMARY KEY (stage_id);

CREATE TABLE stadium (
    stadium_id bigint NOT NULL,
    name text,
    city_id bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE stadium ADD CONSTRAINT stadium_pkey PRIMARY KEY (stadium_id);

CREATE TABLE team (
    team_id bigint NOT NULL,
    country_code text,
    association_code text,
    confederation_code text,
    name text,
    display_name text,
    short_name text,
    gender text,
    type text,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE team ADD CONSTRAINT team_pkey PRIMARY KEY (team_id);

CREATE TABLE squad_player (
    team_id bigint NOT NULL,
    player_id bigint NOT NULL,
    season_id bigint NOT NULL,
    jersey_num bigint,
    "position" text
);

ALTER TABLE squad_player ADD CONSTRAINT squad_player_pkey PRIMARY KEY (team_id, player_id, season_id);

CREATE TABLE match (
    match_id bigint NOT NULL,
    competition_id bigint,
    season_id bigint,
    stage_id bigint,
    group_id bigint,
    attendance bigint,
    date timestamp with time zone,
    local_date timestamp with time zone,
    home_team_id bigint,
    home_team_tactics text,
    away_team_id bigint,
    away_team_tactics text,
    regular_score_home bigint,
    regular_score_away bigint,
    penalty_shootout_score_home bigint,
    penalty_shootout_score_away bigint,
    stadium_id bigint,
    match_time text,
    winner_id bigint,
    place_holder_home text,
    place_holder_away text,
    match_status text,
    result_type text,
    match_number bigint,
    created_at timestamp with time zone,
    updated_at timestamp with time zone
);

ALTER TABLE match ADD CONSTRAINT match_pkey PRIMARY KEY (match_id);

CREATE TABLE match_player (
    match_id bigint NOT NULL,
    competition_id bigint,
    season_id bigint,
    stage_id bigint,
    group_id bigint,
    team_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_id bigint NOT NULL,
    shirt_number bigint,
    status text,
    captain boolean,
    "position" text,
    field_status text,
    lineup_x real,
    lineup_y real
);

ALTER TABLE match_player ADD CONSTRAINT match_player_pkey PRIMARY KEY (match_id, team_id, sequence, player_id);

CREATE TABLE match_goal (
    match_id bigint NOT NULL,
    competition_id bigint,
    season_id bigint,
    stage_id bigint,
    group_id bigint,
    team_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_id bigint,
    player_team_id bigint,
    type text,
    -- FIFA's IdAssistPlayer on a goal: the goalkeeper who conceded it in 2022,
    -- null in 2026. Not an assist; real assists live in match_assist.
    conceded_goalkeeper_id bigint,
    minute text,
    period text
);

ALTER TABLE match_goal ADD CONSTRAINT match_goal_pkey PRIMARY KEY (match_id, team_id, sequence);

CREATE TABLE match_booking (
    match_id bigint NOT NULL,
    competition_id bigint,
    season_id bigint,
    stage_id bigint,
    group_id bigint,
    team_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_id bigint,
    card text,
    minute text,
    period text
);

ALTER TABLE match_booking ADD CONSTRAINT match_booking_pkey PRIMARY KEY (match_id, team_id, sequence);

-- player_on_id is nullable: FIFA never recorded who came on for a handful
-- of old matches, and 0 would wrongly read as a real player ID.
CREATE TABLE match_substitution (
    match_id bigint NOT NULL,
    competition_id bigint,
    season_id bigint,
    stage_id bigint,
    group_id bigint,
    team_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_off_id bigint,
    player_on_id bigint,
    minute text,
    period text,
    reason text,
    substitute_position text
);

ALTER TABLE match_substitution ADD CONSTRAINT match_substitution_pkey PRIMARY KEY (match_id, team_id, sequence);

-- match_penalty and match_assist hold the penalties and real assists from
-- FIFA's match timeline (GET /timelines/{idMatch}), which match details
-- (GET /live/football/{idMatch}) leave out. They are filled by a consumer
-- group of their own, in parallel with match details, so neither references
-- match_goal: the read side joins a match_assist to its goal on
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

-- The national sides hosting a season (three for the 2026 World Cup).
CREATE TABLE season_host_team (
    season_id bigint NOT NULL,
    team_id bigint NOT NULL
);

ALTER TABLE season_host_team ADD CONSTRAINT season_host_team_pkey PRIMARY KEY (season_id, team_id);

-- FIFA's per-season aggregate numbers (competition statistics endpoint).
CREATE TABLE season_stats (
    season_id bigint NOT NULL,
    avg_attendance bigint,
    avg_total_attempts double precision,
    goals_per_match double precision,
    goals_scored bigint,
    matches_played bigint,
    qualified_teams bigint,
    red_cards_per_match double precision,
    yellow_cards_per_match double precision,
    start_date timestamp with time zone,
    end_date timestamp with time zone
);

ALTER TABLE season_stats ADD CONSTRAINT season_stats_pkey PRIMARY KEY (season_id);

-- One row per team in a group or league stage, as FIFA computes the table.
-- group_id is null for a stage without groups.
CREATE TABLE standing (
    season_id bigint NOT NULL,
    competition_id bigint,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    position bigint,
    played bigint,
    won bigint,
    drawn bigint,
    lost bigint,
    goals_for bigint,
    goals_against bigint,
    goal_difference bigint,
    points bigint,
    qualification_status text,
    fair_play_coefficient double precision,
    team_conduct_score bigint
);

ALTER TABLE standing ADD CONSTRAINT standing_pkey PRIMARY KEY (stage_id, team_id);

-- FIFA's season top scorers: goals exclude penalty shootout kicks.
CREATE TABLE season_top_scorer (
    season_id bigint NOT NULL,
    player_id bigint NOT NULL,
    team_id bigint,
    rank bigint,
    matches_played bigint,
    minutes_played bigint,
    goals bigint,
    assists bigint,
    penalty_goals bigint,
    attempts bigint,
    attempts_on_target bigint
);

ALTER TABLE season_top_scorer ADD CONSTRAINT season_top_scorer_pkey PRIMARY KEY (season_id, player_id);

-- Foreign keys, parent tables before their children.

ALTER TABLE city ADD CONSTRAINT fk_city_country
    FOREIGN KEY (country_code) REFERENCES country (country_code);

ALTER TABLE confederation ADD CONSTRAINT fk_confederation_country
    FOREIGN KEY (country_code) REFERENCES country (country_code);

ALTER TABLE referee ADD CONSTRAINT fk_referee_country
    FOREIGN KEY (country_code) REFERENCES country (country_code);

ALTER TABLE season ADD CONSTRAINT fk_season_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);

ALTER TABLE stage ADD CONSTRAINT fk_stage_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE stage ADD CONSTRAINT fk_stage_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);

ALTER TABLE "group" ADD CONSTRAINT fk_group_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE "group" ADD CONSTRAINT fk_group_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE "group" ADD CONSTRAINT fk_group_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);

ALTER TABLE stadium ADD CONSTRAINT fk_stadium_city
    FOREIGN KEY (city_id) REFERENCES city (city_id);

ALTER TABLE team ADD CONSTRAINT fk_team_country
    FOREIGN KEY (country_code) REFERENCES country (country_code);
ALTER TABLE team ADD CONSTRAINT fk_team_confederation
    FOREIGN KEY (confederation_code) REFERENCES confederation (confederation_code);

ALTER TABLE squad_player ADD CONSTRAINT fk_squad_player_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);
ALTER TABLE squad_player ADD CONSTRAINT fk_squad_player_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);
ALTER TABLE squad_player ADD CONSTRAINT fk_squad_player_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);

ALTER TABLE match ADD CONSTRAINT fk_match_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE match ADD CONSTRAINT fk_match_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE match ADD CONSTRAINT fk_match_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE match ADD CONSTRAINT fk_match_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE match ADD CONSTRAINT fk_match_home_team
    FOREIGN KEY (home_team_id) REFERENCES team (team_id);
ALTER TABLE match ADD CONSTRAINT fk_match_away_team
    FOREIGN KEY (away_team_id) REFERENCES team (team_id);
ALTER TABLE match ADD CONSTRAINT fk_match_stadium
    FOREIGN KEY (stadium_id) REFERENCES stadium (stadium_id);
ALTER TABLE match ADD CONSTRAINT fk_match_winner_team
    FOREIGN KEY (winner_id) REFERENCES team (team_id);


ALTER TABLE match_player ADD CONSTRAINT fk_match_player_match
    FOREIGN KEY (match_id) REFERENCES match (match_id);
ALTER TABLE match_player ADD CONSTRAINT fk_match_player_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE match_player ADD CONSTRAINT fk_match_player_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE match_player ADD CONSTRAINT fk_match_player_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE match_player ADD CONSTRAINT fk_match_player_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE match_player ADD CONSTRAINT fk_match_player_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);
ALTER TABLE match_player ADD CONSTRAINT fk_match_player_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);

ALTER TABLE match_goal ADD CONSTRAINT fk_match_goal_match
    FOREIGN KEY (match_id) REFERENCES match (match_id);
ALTER TABLE match_goal ADD CONSTRAINT fk_match_goal_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE match_goal ADD CONSTRAINT fk_match_goal_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE match_goal ADD CONSTRAINT fk_match_goal_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE match_goal ADD CONSTRAINT fk_match_goal_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE match_goal ADD CONSTRAINT fk_match_goal_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);
ALTER TABLE match_goal ADD CONSTRAINT fk_match_goal_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);
ALTER TABLE match_goal ADD CONSTRAINT fk_match_goal_player_team
    FOREIGN KEY (player_team_id) REFERENCES team (team_id);
ALTER TABLE match_goal ADD CONSTRAINT fk_match_goal_conceded_goalkeeper
    FOREIGN KEY (conceded_goalkeeper_id) REFERENCES player (player_id);

ALTER TABLE match_booking ADD CONSTRAINT fk_match_booking_match
    FOREIGN KEY (match_id) REFERENCES match (match_id);
ALTER TABLE match_booking ADD CONSTRAINT fk_match_booking_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE match_booking ADD CONSTRAINT fk_match_booking_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE match_booking ADD CONSTRAINT fk_match_booking_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE match_booking ADD CONSTRAINT fk_match_booking_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE match_booking ADD CONSTRAINT fk_match_booking_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);
ALTER TABLE match_booking ADD CONSTRAINT fk_match_booking_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);

ALTER TABLE match_substitution ADD CONSTRAINT fk_match_substitution_match
    FOREIGN KEY (match_id) REFERENCES match (match_id);
ALTER TABLE match_substitution ADD CONSTRAINT fk_match_substitution_competition
    FOREIGN KEY (competition_id) REFERENCES competition (competition_id);
ALTER TABLE match_substitution ADD CONSTRAINT fk_match_substitution_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE match_substitution ADD CONSTRAINT fk_match_substitution_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE match_substitution ADD CONSTRAINT fk_match_substitution_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE match_substitution ADD CONSTRAINT fk_match_substitution_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);
ALTER TABLE match_substitution ADD CONSTRAINT fk_match_substitution_player_off
    FOREIGN KEY (player_off_id) REFERENCES player (player_id);
ALTER TABLE match_substitution ADD CONSTRAINT fk_match_substitution_player_on
    FOREIGN KEY (player_on_id) REFERENCES player (player_id);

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

ALTER TABLE season ADD CONSTRAINT fk_season_champion
    FOREIGN KEY (champion_team_id) REFERENCES team (team_id);

ALTER TABLE season_host_team ADD CONSTRAINT fk_season_host_team_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE season_host_team ADD CONSTRAINT fk_season_host_team_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

ALTER TABLE season_stats ADD CONSTRAINT fk_season_stats_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);

ALTER TABLE standing ADD CONSTRAINT fk_standing_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE standing ADD CONSTRAINT fk_standing_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE standing ADD CONSTRAINT fk_standing_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE standing ADD CONSTRAINT fk_standing_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

ALTER TABLE season_top_scorer ADD CONSTRAINT fk_season_top_scorer_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE season_top_scorer ADD CONSTRAINT fk_season_top_scorer_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);
ALTER TABLE season_top_scorer ADD CONSTRAINT fk_season_top_scorer_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

-- Player 58666 (referenced by match_player/match_goal for match 1150,
-- Brazil 6-5 Poland, 1938-06-05) is missing from the squad endpoint this
-- client ingests (GET /teams/squads/all/{competition}/{season}) — Poland's
-- 1938 squad list omits him even though FIFA's own /players/{idPlayer}
-- endpoint has him. This inserts his real data directly so the FK is
-- satisfied without a placeholder.
INSERT INTO player (player_id, name, short_name, birth_date, weight, height, created_at, updated_at)
VALUES (58666, 'Fryedryk SZERFKE', 'Fryedryk SZERFKE', '1909-09-07', 0, 0, now(), now())
ON CONFLICT (player_id) DO NOTHING;
