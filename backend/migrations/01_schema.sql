-- Full schema: tables, primary keys, foreign keys, check constraints, indexes,
-- the admin change notifications and the seed rows the application expects.
--
-- No sequences/defaults on the primary keys: every row's ID is FIFA's own ID,
-- always supplied explicitly on insert, so there's nothing for auto-increment to
-- do (admin_job_run.run_id is the exception: our own run counter).
--
-- Foreign keys are hand-written and live after the tables, parents before their
-- children, rather than being left to an ORM's AutoMigrate (see AGENTS.md).

CREATE TABLE city (
    city_id bigint NOT NULL,
    name text NOT NULL,
    country_code text NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT city_pkey PRIMARY KEY (city_id)
);

CREATE TABLE competition (
    competition_id bigint NOT NULL,
    name text NOT NULL,
    gender text NOT NULL DEFAULT '',
    age_type text NOT NULL DEFAULT '',
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT competition_pkey PRIMARY KEY (competition_id)
);

CREATE TABLE confederation (
    confederation_code text NOT NULL,
    name text NOT NULL,
    acronym text NOT NULL DEFAULT '',
    country_code text NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT confederation_pkey PRIMARY KEY (confederation_code)
);

CREATE TABLE country (
    country_code text NOT NULL,
    name text NOT NULL,
    alias text NOT NULL DEFAULT '',
    iso2_code text NOT NULL DEFAULT '',
    iso3_code text NOT NULL DEFAULT '',
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT country_pkey PRIMARY KEY (country_code)
);

CREATE TABLE failed_event (
    event_id text NOT NULL,
    event_type text NOT NULL,
    handler text NOT NULL DEFAULT '',
    metadata jsonb NOT NULL DEFAULT '{}',
    payload text NOT NULL,
    reason text NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT failed_event_pkey PRIMARY KEY (event_id, handler)
);

CREATE TABLE "group" (
    group_id bigint NOT NULL,
    season_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    name text NOT NULL,
    start_date timestamp with time zone,
    end_date timestamp with time zone,
    "order" bigint NOT NULL DEFAULT 0,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT group_pkey PRIMARY KEY (group_id)
);

CREATE TABLE player (
    player_id bigint NOT NULL,
    name text NOT NULL,
    short_name text NOT NULL DEFAULT '',
    birth_date timestamp with time zone,
    weight double precision NOT NULL DEFAULT 0,
    height double precision NOT NULL DEFAULT 0,
    photo_url text NOT NULL DEFAULT '',
    photo_guid text NOT NULL DEFAULT '',
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT player_pkey PRIMARY KEY (player_id)
);

CREATE TABLE referee (
    referee_id bigint NOT NULL,
    association_code text NOT NULL DEFAULT '',
    name text NOT NULL,
    country_code text NOT NULL,
    birth_date timestamp with time zone,
    role text NOT NULL DEFAULT '',
    height bigint NOT NULL DEFAULT 0,
    weight bigint NOT NULL DEFAULT 0,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT referee_pkey PRIMARY KEY (referee_id)
);

CREATE TABLE season (
    season_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    name text NOT NULL,
    abbreviation text NOT NULL DEFAULT '',
    start_date timestamp with time zone,
    end_date timestamp with time zone,
    -- Filled once the season's matches are in, from FIFA's season bracket;
    -- null while the season has no winner yet.
    champion_team_id bigint,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT season_pkey PRIMARY KEY (season_id)
);

CREATE TABLE stage (
    stage_id bigint NOT NULL,
    season_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    name text NOT NULL,
    start_date timestamp with time zone,
    end_date timestamp with time zone,
    type text NOT NULL DEFAULT '',
    "order" bigint NOT NULL DEFAULT 0,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT stage_pkey PRIMARY KEY (stage_id)
);

CREATE TABLE stadium (
    stadium_id bigint NOT NULL,
    name text NOT NULL,
    city_id bigint,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT stadium_pkey PRIMARY KEY (stadium_id)
);

CREATE TABLE team (
    team_id bigint NOT NULL,
    country_code text NOT NULL,
    association_code text NOT NULL DEFAULT '',
    confederation_code text NOT NULL,
    name text NOT NULL,
    display_name text NOT NULL DEFAULT '',
    short_name text NOT NULL DEFAULT '',
    gender text NOT NULL DEFAULT '',
    type text NOT NULL DEFAULT '',
    age_type text NOT NULL DEFAULT '',
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT team_pkey PRIMARY KEY (team_id)
);

-- No foreign keys: the pairs are known before either team is stored.
CREATE TABLE team_heir (
    team_id bigint NOT NULL,
    heir_team_id bigint NOT NULL,
    CONSTRAINT team_heir_pkey PRIMARY KEY (team_id)
);

CREATE TABLE squad_player (
    team_id bigint NOT NULL,
    player_id bigint NOT NULL,
    season_id bigint NOT NULL,
    jersey_num bigint,
    "position" text NOT NULL DEFAULT '',
    CONSTRAINT squad_player_pkey PRIMARY KEY (team_id, player_id, season_id)
);

CREATE TABLE match (
    match_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    season_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    attendance bigint CHECK (attendance >= 0),
    date timestamp with time zone NOT NULL,
    local_date timestamp with time zone NOT NULL,
    -- NULL while FIFA has not decided the side yet (knockout slot, playoff).
    home_team_id bigint,
    home_team_tactics text,
    away_team_id bigint,
    away_team_tactics text,
    -- NULL (not 0) until the match is played.
    regular_score_home bigint CHECK (regular_score_home >= 0),
    regular_score_away bigint CHECK (regular_score_away >= 0),
    penalty_shootout_score_home bigint CHECK (penalty_shootout_score_home >= 0),
    penalty_shootout_score_away bigint CHECK (penalty_shootout_score_away >= 0),
    stadium_id bigint NOT NULL,
    match_time text,
    winner_id bigint,
    place_holder_home text,
    place_holder_away text,
    match_status text NOT NULL DEFAULT '',
    result_type text NOT NULL DEFAULT '',
    match_number bigint NOT NULL DEFAULT 0,
    -- The match's key in the fdh-api (Properties.IdIFES); NULL when FIFA sent none.
    ifes_id bigint,
    -- api.fifa.com's BallPossession.OverallHome/Away, a percentage (0-100). NULL when FIFA
    -- sent none (every 2026 match so far); never 0, which would be a real, wrong value.
    home_possession double precision CHECK (home_possession >= 0 AND home_possession <= 100),
    away_possession double precision CHECK (away_possession >= 0 AND away_possession <= 100),
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT match_pkey PRIMARY KEY (match_id),
    CONSTRAINT match_shootout_score_pair CHECK ((penalty_shootout_score_home IS NULL) = (penalty_shootout_score_away IS NULL))
);

CREATE TABLE match_player (
    match_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    season_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_id bigint NOT NULL,
    shirt_number bigint NOT NULL DEFAULT 0,
    status text NOT NULL DEFAULT '',
    captain boolean NOT NULL DEFAULT false,
    "position" text NOT NULL DEFAULT '',
    field_status text NOT NULL DEFAULT '',
    lineup_x double precision NOT NULL DEFAULT 0,
    lineup_y double precision NOT NULL DEFAULT 0,
    CONSTRAINT match_player_pkey PRIMARY KEY (match_id, team_id, sequence, player_id)
);

CREATE TABLE match_goal (
    match_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    season_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_id bigint NOT NULL,
    player_team_id bigint NOT NULL,
    type text NOT NULL DEFAULT '',
    -- FIFA's IdAssistPlayer on a goal: the goalkeeper who conceded it in 2022,
    -- null in 2026. Not an assist; real assists live in match_assist.
    conceded_goalkeeper_id bigint,
    minute text NOT NULL DEFAULT '',
    period text NOT NULL DEFAULT '',
    CONSTRAINT match_goal_pkey PRIMARY KEY (match_id, team_id, sequence)
);

CREATE TABLE match_booking (
    match_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    season_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_id bigint,
    card text NOT NULL DEFAULT '',
    minute text NOT NULL DEFAULT '',
    period text NOT NULL DEFAULT '',
    CONSTRAINT match_booking_pkey PRIMARY KEY (match_id, team_id, sequence)
);

-- A substitution needs both players. When FIFA omits one (a handful of old
-- matches never recorded who came on), the row waits in
-- match_substitution_review until the admin picks the missing player.
CREATE TABLE match_substitution (
    match_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    season_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_off_id bigint NOT NULL,
    player_on_id bigint NOT NULL,
    minute text NOT NULL DEFAULT '',
    period text NOT NULL DEFAULT '',
    reason text NOT NULL DEFAULT '',
    substitute_position text NOT NULL DEFAULT '',
    CONSTRAINT match_substitution_pkey PRIMARY KEY (match_id, team_id, sequence)
);

-- A substitution FIFA sent without one of its players, waiting for the admin
-- to name it. The side FIFA did send is filled, the other is NULL until the
-- row moves to match_substitution (the admin's "Revisão" tab).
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

-- The officials of a match (GET /live/football/{idMatch}, Officials): 8 or 9
-- per match, each with the job it did there (official_type, FIFA's OfficialType,
-- not the season-wide referee.role). official_id is the id of the season's
-- referee but is not a foreign key: that list is a separate fetch.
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
    competition_id bigint NOT NULL,
    season_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    event_id bigint NOT NULL,
    sequence bigint NOT NULL,
    player_id bigint NOT NULL,
    goalkeeper_id bigint,
    outcome text NOT NULL DEFAULT '',
    minute text NOT NULL DEFAULT '',
    period text NOT NULL DEFAULT '',
    shootout_score_home bigint NOT NULL DEFAULT 0 CHECK (shootout_score_home >= 0),
    shootout_score_away bigint NOT NULL DEFAULT 0 CHECK (shootout_score_away >= 0),
    CONSTRAINT match_penalty_pkey PRIMARY KEY (match_id, event_id)
);

-- One row per assisted goal. event_id, scorer_id, minute and period are the
-- goal's.
CREATE TABLE match_assist (
    match_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    season_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    event_id bigint NOT NULL,
    scorer_id bigint NOT NULL,
    assist_player_id bigint NOT NULL,
    minute text NOT NULL DEFAULT '',
    period text NOT NULL DEFAULT '',
    CONSTRAINT match_assist_pkey PRIMARY KEY (match_id, event_id)
);

-- The national sides hosting a season (three for the 2026 World Cup).
CREATE TABLE season_host_team (
    season_id bigint NOT NULL,
    team_id bigint NOT NULL,
    CONSTRAINT season_host_team_pkey PRIMARY KEY (season_id, team_id)
);

-- FIFA's per-season aggregate numbers (competition statistics endpoint).
-- source is 'fifa' for what the API sent and 'derived' for a row recomputed
-- from match data by the admin's statistics recompute (FIFA sends zeros for a running
-- season); a zero from FIFA never overwrites a derived row.
CREATE TABLE season_stats (
    season_id bigint NOT NULL,
    avg_attendance bigint NOT NULL DEFAULT 0 CHECK (avg_attendance >= 0),
    avg_total_attempts double precision NOT NULL DEFAULT 0,
    goals_per_match double precision NOT NULL DEFAULT 0,
    goals_scored bigint NOT NULL DEFAULT 0 CHECK (goals_scored >= 0),
    matches_played bigint NOT NULL DEFAULT 0 CHECK (matches_played >= 0),
    qualified_teams bigint NOT NULL DEFAULT 0 CHECK (qualified_teams >= 0),
    red_cards_per_match double precision NOT NULL DEFAULT 0,
    yellow_cards_per_match double precision NOT NULL DEFAULT 0,
    start_date timestamp with time zone,
    end_date timestamp with time zone,
    source text NOT NULL DEFAULT 'fifa' CHECK (source IN ('fifa', 'derived')),
    CONSTRAINT season_stats_pkey PRIMARY KEY (season_id)
);

-- One row per team in a group or league stage, as FIFA computes the table.
-- group_id is null for a stage without groups.
CREATE TABLE standing (
    season_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    position bigint NOT NULL DEFAULT 0 CHECK (position >= 0),
    played bigint NOT NULL DEFAULT 0 CHECK (played >= 0),
    won bigint NOT NULL DEFAULT 0 CHECK (won >= 0),
    drawn bigint NOT NULL DEFAULT 0 CHECK (drawn >= 0),
    lost bigint NOT NULL DEFAULT 0 CHECK (lost >= 0),
    goals_for bigint NOT NULL DEFAULT 0 CHECK (goals_for >= 0),
    goals_against bigint NOT NULL DEFAULT 0 CHECK (goals_against >= 0),
    goal_difference bigint NOT NULL DEFAULT 0,
    points bigint NOT NULL DEFAULT 0 CHECK (points >= 0),
    qualification_status text NOT NULL DEFAULT '',
    fair_play_coefficient double precision NOT NULL DEFAULT 0,
    team_conduct_score bigint NOT NULL DEFAULT 0,
    CONSTRAINT standing_pkey PRIMARY KEY (stage_id, team_id)
);

-- FIFA's season top scorers: goals exclude penalty shootout kicks. source has
-- the same meaning as in season_stats; minutes_played, attempts and
-- attempts_on_target only come from FIFA.
CREATE TABLE season_top_scorer (
    season_id bigint NOT NULL,
    player_id bigint NOT NULL,
    team_id bigint NOT NULL,
    rank bigint NOT NULL DEFAULT 0 CHECK (rank >= 0),
    matches_played bigint NOT NULL DEFAULT 0 CHECK (matches_played >= 0),
    minutes_played bigint NOT NULL DEFAULT 0 CHECK (minutes_played >= 0),
    goals bigint NOT NULL DEFAULT 0 CHECK (goals >= 0),
    assists bigint NOT NULL DEFAULT 0 CHECK (assists >= 0),
    penalty_goals bigint NOT NULL DEFAULT 0 CHECK (penalty_goals >= 0),
    attempts bigint NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    attempts_on_target bigint NOT NULL DEFAULT 0 CHECK (attempts_on_target >= 0),
    source text NOT NULL DEFAULT 'fifa' CHECK (source IN ('fifa', 'derived')),
    CONSTRAINT season_top_scorer_pkey PRIMARY KEY (season_id, player_id)
);

-- FIFA's season top attempts per player (available from 2018 onwards).
CREATE TABLE season_top_attempt (
    season_id bigint NOT NULL,
    player_id bigint NOT NULL,
    team_id bigint NOT NULL,
    rank bigint NOT NULL DEFAULT 0 CHECK (rank >= 0),
    matches_played bigint NOT NULL DEFAULT 0 CHECK (matches_played >= 0),
    minutes_played bigint NOT NULL DEFAULT 0 CHECK (minutes_played >= 0),
    attempts bigint NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    attempts_on_target bigint NOT NULL DEFAULT 0 CHECK (attempts_on_target >= 0),
    attempts_off_target bigint NOT NULL DEFAULT 0 CHECK (attempts_off_target >= 0),
    attempts_woodwork bigint NOT NULL DEFAULT 0 CHECK (attempts_woodwork >= 0),
    attempts_blocked bigint NOT NULL DEFAULT 0 CHECK (attempts_blocked >= 0),
    CONSTRAINT season_top_attempt_pkey PRIMARY KEY (season_id, player_id)
);

-- FIFA's season disciplinary cards per player.
CREATE TABLE season_top_card (
    season_id bigint NOT NULL,
    player_id bigint NOT NULL,
    team_id bigint NOT NULL,
    rank bigint NOT NULL DEFAULT 0 CHECK (rank >= 0),
    matches_played bigint NOT NULL DEFAULT 0 CHECK (matches_played >= 0),
    minutes_played bigint NOT NULL DEFAULT 0 CHECK (minutes_played >= 0),
    yellow_cards bigint NOT NULL DEFAULT 0 CHECK (yellow_cards >= 0),
    double_yellow_cards bigint NOT NULL DEFAULT 0 CHECK (double_yellow_cards >= 0),
    red_cards bigint NOT NULL DEFAULT 0 CHECK (red_cards >= 0),
    fouls_committed bigint NOT NULL DEFAULT 0 CHECK (fouls_committed >= 0),
    fouls_suffered bigint NOT NULL DEFAULT 0 CHECK (fouls_suffered >= 0),
    CONSTRAINT season_top_card_pkey PRIMARY KEY (season_id, player_id)
);

-- FIFA's season goalkeeper saves table (available for 2018 and 2022).
CREATE TABLE season_top_saver (
    season_id bigint NOT NULL,
    player_id bigint NOT NULL,
    team_id bigint NOT NULL,
    rank bigint NOT NULL DEFAULT 0 CHECK (rank >= 0),
    matches_played bigint NOT NULL DEFAULT 0 CHECK (matches_played >= 0),
    minutes_played bigint NOT NULL DEFAULT 0 CHECK (minutes_played >= 0),
    saves bigint NOT NULL DEFAULT 0 CHECK (saves >= 0),
    saves_rate double precision NOT NULL DEFAULT 0 CHECK (saves_rate >= 0),
    CONSTRAINT season_top_saver_pkey PRIMARY KEY (season_id, player_id)
);

-- FIFA's individual season awards (Golden Ball, Golden Boot, Golden Glove, Young
-- Player and their silver and bronze versions). One row per winner, so a shared
-- award has several. Team awards are not stored.
CREATE TABLE season_award (
    season_id bigint NOT NULL,
    kind text NOT NULL,
    player_id bigint NOT NULL,
    team_id bigint NOT NULL,
    position bigint NOT NULL DEFAULT 1 CHECK (position >= 1),
    CONSTRAINT season_award_pkey PRIMARY KEY (season_id, kind, player_id)
);

-- The national sides FIFA lists as qualified for a season
-- (GET /teamsqualified/season/{id}), before any match names them: an upcoming
-- edition lists its teams here while its fixtures still show placeholders. It
-- is what the edition's team list adds to the teams found in its matches.
-- The coaches FIFA lists for a team in a season (GET /coaches/season/{id}): the
-- manager and the assistants, told apart by role (the String of football.CoachRole).
-- A coach can work for another team in another edition, so the key carries both.
-- country_code is FIFA's and has no foreign key, like a player's.
CREATE TABLE coach (
    season_id bigint NOT NULL,
    team_id bigint NOT NULL,
    coach_id bigint NOT NULL,
    name text NOT NULL,
    birth_date timestamp with time zone,
    country_code text NOT NULL DEFAULT '',
    role text NOT NULL DEFAULT '',
    join_date timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT coach_pkey PRIMARY KEY (season_id, team_id, coach_id)
);

CREATE TABLE season_qualified_team (
    season_id bigint NOT NULL,
    team_id bigint NOT NULL,
    CONSTRAINT season_qualified_team_pkey PRIMARY KEY (season_id, team_id)
);

-- FIFA's ranking of the third-placed teams of the groups
-- (GET /groupstanding/third/{id}), for the editions where the best ones go through
-- to the knockout stage: one row per team, with the same columns as standing, where
-- position is the rank among the thirds, not the position in the group (the group
-- table keeps that one). An edition without the ranking has no row. Each run
-- replaces the season's rows, since a team can leave the ranking while the groups
-- are still being played.
CREATE TABLE third_place_standing (
    season_id bigint NOT NULL,
    competition_id bigint NOT NULL,
    stage_id bigint NOT NULL,
    group_id bigint,
    team_id bigint NOT NULL,
    position bigint NOT NULL DEFAULT 0 CHECK (position >= 0),
    played bigint NOT NULL DEFAULT 0 CHECK (played >= 0),
    won bigint NOT NULL DEFAULT 0 CHECK (won >= 0),
    drawn bigint NOT NULL DEFAULT 0 CHECK (drawn >= 0),
    lost bigint NOT NULL DEFAULT 0 CHECK (lost >= 0),
    goals_for bigint NOT NULL DEFAULT 0 CHECK (goals_for >= 0),
    goals_against bigint NOT NULL DEFAULT 0 CHECK (goals_against >= 0),
    goal_difference bigint NOT NULL DEFAULT 0,
    points bigint NOT NULL DEFAULT 0 CHECK (points >= 0),
    qualification_status text NOT NULL DEFAULT '',
    fair_play_coefficient double precision NOT NULL DEFAULT 0,
    team_conduct_score bigint NOT NULL DEFAULT 0,
    CONSTRAINT third_place_standing_pkey PRIMARY KEY (stage_id, team_id)
);

-- FIFA's world ranking of the national teams, one row per team and publication
-- (published_at, the official date of the ranking schedule): the admin's refresh
-- stores the latest approved publication of each gender, so the history builds up
-- as it is run again. It feeds the win probability of the upcoming matches. It has
-- no foreign key to team: the ranking lists every national team and only those that
-- played a stored match are in team. points is FIFA's ranking points; gender follows
-- FIFA (1 male, 2 female).
CREATE TABLE team_ranking (
    team_id bigint NOT NULL,
    published_at timestamp with time zone NOT NULL,
    country_code text NOT NULL DEFAULT '',
    gender smallint NOT NULL CHECK (gender IN (1, 2)),
    -- 0: FIFA lists the team with points but no position (too few or no recent matches).
    rank integer NOT NULL CHECK (rank >= 0),
    points double precision NOT NULL CHECK (points >= 0),
    rated_matches integer NOT NULL DEFAULT 0 CHECK (rated_matches >= 0),
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT team_ranking_pkey PRIMARY KEY (team_id, published_at)
);

-- Where to watch: the channels FIFA lists for a match in a country
-- (GET /watch/season/{id}/{country}). broadcast_country is the list of countries the
-- ingestion fetches, edited in the admin. It has no foreign key to country: the code
-- is FIFA's and the list is configuration. match_broadcast holds one row per match,
-- country and channel, replaced per season and country on each fetch (the schedule
-- changes), so a country removed from the list keeps what it had stored.
CREATE TABLE broadcast_country (
    country_code text NOT NULL CHECK (country_code ~ '^[A-Z]{3}$'),
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT broadcast_country_pkey PRIMARY KEY (country_code)
);

CREATE TABLE match_broadcast (
    match_id bigint NOT NULL,
    country_code text NOT NULL CHECK (country_code ~ '^[A-Z]{3}$'),
    channel_id bigint NOT NULL,
    name text NOT NULL DEFAULT '',
    logo_url text NOT NULL DEFAULT '',
    url text NOT NULL DEFAULT '',
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT match_broadcast_pkey PRIMARY KEY (match_id, country_code, channel_id)
);

-- The fdh-api's advanced statistics (FIFA's undocumented fdh-api.fifa.com), stored by
-- (name, value) rather than one column per metric: the set of names grows (110 per
-- team in 2022, 141 in 2026) and a name the code has never seen is data. Only the
-- match and the season are foreign keys: team_id 0 is the entry FIFA files under -1
-- (no team: contested possession), and a player can be missing from player (the
-- squads omit some who played).
CREATE TABLE match_team_stat (
    match_id bigint NOT NULL,
    team_id bigint NOT NULL DEFAULT 0,
    name text NOT NULL,
    value double precision NOT NULL,
    CONSTRAINT match_team_stat_pkey PRIMARY KEY (match_id, team_id, name)
);

CREATE TABLE match_player_stat (
    match_id bigint NOT NULL,
    player_id bigint NOT NULL,
    name text NOT NULL,
    value double precision NOT NULL,
    CONSTRAINT match_player_stat_pkey PRIMARY KEY (match_id, player_id, name)
);

CREATE TABLE season_team_stat (
    season_id bigint NOT NULL,
    team_id bigint NOT NULL DEFAULT 0,
    name text NOT NULL,
    value double precision NOT NULL,
    CONSTRAINT season_team_stat_pkey PRIMARY KEY (season_id, team_id, name)
);

CREATE TABLE season_player_stat (
    season_id bigint NOT NULL,
    player_id bigint NOT NULL,
    name text NOT NULL,
    value double precision NOT NULL,
    CONSTRAINT season_player_stat_pkey PRIMARY KEY (season_id, player_id, name)
);

-- Power rankings are one row per player and category: outfield players score on
-- attacking, defensive and creativity, goalkeepers on in_possession and
-- defending_the_goal. rank_change is NULL when FIFA sends none (not the same as 0),
-- rank_within_team is NULL for goalkeepers.
CREATE TABLE match_power_ranking (
    match_id bigint NOT NULL,
    player_id bigint NOT NULL,
    category text NOT NULL,
    team_id bigint NOT NULL,
    score double precision NOT NULL,
    rank bigint NOT NULL CHECK (rank >= 0),
    rank_change bigint,
    rank_within_team bigint CHECK (rank_within_team >= 0),
    CONSTRAINT match_power_ranking_pkey PRIMARY KEY (match_id, player_id, category)
);

CREATE TABLE season_power_ranking (
    season_id bigint NOT NULL,
    player_id bigint NOT NULL,
    category text NOT NULL,
    team_id bigint NOT NULL,
    score double precision NOT NULL,
    rank bigint NOT NULL CHECK (rank >= 0),
    rank_change bigint,
    rank_within_team bigint CHECK (rank_within_team >= 0),
    CONSTRAINT season_power_ranking_pkey PRIMARY KEY (season_id, player_id, category)
);

-- Run history of the admin jobs (one row per run, not per attempt: the worker's
-- retries update the same row). result holds what the job reported, as JSON shaped
-- by the job type. A run is 'queued' when the API enqueues it, 'running' once the
-- worker picks it up and ends 'succeeded' or 'failed'. An 'ingestion' run has no
-- season and its competition may not be stored yet, so competition_id carries no
-- foreign key. The partial unique indexes below allow one active run per season for
-- 'season_stats' and 'broadcasts', one per competition for 'ingestion' and a single
-- one overall for 'stadium_photos' and 'player_photos' (the photo source's rate limit
-- is global) and 'team_rankings', so two clicks never overlap.
CREATE TABLE admin_job_run (
    run_id bigint GENERATED ALWAYS AS IDENTITY,
    job_type text NOT NULL,
    season_id bigint,
    competition_id bigint,
    force boolean NOT NULL DEFAULT false,
    status text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'succeeded', 'failed')),
    result jsonb,
    error text NOT NULL DEFAULT '',
    requested_at timestamp with time zone NOT NULL DEFAULT now(),
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    CONSTRAINT admin_job_run_pkey PRIMARY KEY (run_id),
    CONSTRAINT admin_job_run_job_type_check CHECK (
        (job_type = 'season_stats' AND season_id IS NOT NULL)
        OR (job_type = 'ingestion' AND competition_id IS NOT NULL)
        OR (job_type = 'broadcasts' AND season_id IS NOT NULL)
        OR job_type IN ('team_rankings', 'stadium_photos', 'player_photos'))
);

-- The progress of an ingestion run: one row per season and step (the name of the
-- consumer handler), seeded 'pending' before the first season is published. The run
-- ends when no step is pending or running: 'failed' if any step failed, else
-- 'succeeded'.
CREATE TABLE admin_job_step (
    run_id bigint NOT NULL,
    season_id bigint NOT NULL,
    step text NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'done', 'failed')),
    error text NOT NULL DEFAULT '',
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    CONSTRAINT admin_job_step_pkey PRIMARY KEY (run_id, season_id, step)
);

-- The download attempts of a stadium's photo, stadium_metadata.photo_url (the file
-- itself lives on disk, in STADIUM_IMAGES_DIR: while it is missing the photo is not
-- stored, whatever a row here says). status is the outcome of the last attempt;
-- attempts counts them; photo_updated_at is when a download last succeeded. A new
-- photo_url deletes the row, so the old file is not shown with the credit of the new
-- one.
CREATE TABLE stadium_photo (
    stadium_id bigint NOT NULL,
    status text NOT NULL CHECK (status IN ('stored', 'failed')),
    last_error text NOT NULL DEFAULT '',
    attempts integer NOT NULL DEFAULT 0,
    last_attempt_at timestamp with time zone NOT NULL DEFAULT now(),
    photo_updated_at timestamp with time zone,
    CONSTRAINT stadium_photo_pkey PRIMARY KEY (stadium_id)
);

-- The switches the admin page turns on and off; the API reads them (cached,
-- refreshed every few seconds) to decide what it shows. A flag the code asks about
-- but the table lacks counts as off. Only the seeded flags exist: the admin toggles
-- them, it does not create new ones.
CREATE TABLE feature_flag (
    name text NOT NULL,
    enabled boolean NOT NULL DEFAULT false,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT feature_flag_pkey PRIMARY KEY (name)
);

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

ALTER TABLE season_top_attempt ADD CONSTRAINT fk_season_top_attempt_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE season_top_attempt ADD CONSTRAINT fk_season_top_attempt_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);
ALTER TABLE season_top_attempt ADD CONSTRAINT fk_season_top_attempt_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

ALTER TABLE season_top_card ADD CONSTRAINT fk_season_top_card_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE season_top_card ADD CONSTRAINT fk_season_top_card_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);
ALTER TABLE season_top_card ADD CONSTRAINT fk_season_top_card_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

ALTER TABLE season_top_saver ADD CONSTRAINT fk_season_top_saver_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE season_top_saver ADD CONSTRAINT fk_season_top_saver_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);
ALTER TABLE season_top_saver ADD CONSTRAINT fk_season_top_saver_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

ALTER TABLE season_award ADD CONSTRAINT fk_season_award_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE season_award ADD CONSTRAINT fk_season_award_player
    FOREIGN KEY (player_id) REFERENCES player (player_id);
ALTER TABLE season_award ADD CONSTRAINT fk_season_award_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

ALTER TABLE season_qualified_team ADD CONSTRAINT fk_season_qualified_team_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE season_qualified_team ADD CONSTRAINT fk_season_qualified_team_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

ALTER TABLE coach ADD CONSTRAINT fk_coach_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE coach ADD CONSTRAINT fk_coach_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

ALTER TABLE third_place_standing ADD CONSTRAINT fk_third_place_standing_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);
ALTER TABLE third_place_standing ADD CONSTRAINT fk_third_place_standing_stage
    FOREIGN KEY (stage_id) REFERENCES stage (stage_id);
ALTER TABLE third_place_standing ADD CONSTRAINT fk_third_place_standing_group
    FOREIGN KEY (group_id) REFERENCES "group" (group_id);
ALTER TABLE third_place_standing ADD CONSTRAINT fk_third_place_standing_team
    FOREIGN KEY (team_id) REFERENCES team (team_id);

ALTER TABLE match_broadcast ADD CONSTRAINT fk_match_broadcast_match
    FOREIGN KEY (match_id) REFERENCES match (match_id);

ALTER TABLE match_team_stat ADD CONSTRAINT fk_match_team_stat_match
    FOREIGN KEY (match_id) REFERENCES match (match_id) ON DELETE CASCADE;

ALTER TABLE match_player_stat ADD CONSTRAINT fk_match_player_stat_match
    FOREIGN KEY (match_id) REFERENCES match (match_id) ON DELETE CASCADE;

ALTER TABLE season_team_stat ADD CONSTRAINT fk_season_team_stat_season
    FOREIGN KEY (season_id) REFERENCES season (season_id) ON DELETE CASCADE;

ALTER TABLE season_player_stat ADD CONSTRAINT fk_season_player_stat_season
    FOREIGN KEY (season_id) REFERENCES season (season_id) ON DELETE CASCADE;

ALTER TABLE match_power_ranking ADD CONSTRAINT fk_match_power_ranking_match
    FOREIGN KEY (match_id) REFERENCES match (match_id) ON DELETE CASCADE;

ALTER TABLE season_power_ranking ADD CONSTRAINT fk_season_power_ranking_season
    FOREIGN KEY (season_id) REFERENCES season (season_id) ON DELETE CASCADE;

ALTER TABLE admin_job_run ADD CONSTRAINT fk_admin_job_run_season
    FOREIGN KEY (season_id) REFERENCES season (season_id);

ALTER TABLE admin_job_step ADD CONSTRAINT fk_admin_job_step_run
    FOREIGN KEY (run_id) REFERENCES admin_job_run (run_id) ON DELETE CASCADE;

ALTER TABLE stadium_photo ADD CONSTRAINT fk_stadium_photo_stadium
    FOREIGN KEY (stadium_id) REFERENCES stadium (stadium_id);

-- Indexes for the FK and filter paths queried by internal/database. PostgreSQL does
-- not auto-index foreign key columns; match_* detail lookups by match_id already use
-- the leftmost prefix of their primary keys.

CREATE INDEX idx_season_competition ON season (competition_id);
CREATE INDEX idx_stage_season ON stage (season_id);
CREATE INDEX idx_group_season ON "group" (season_id);
CREATE INDEX idx_match_season ON match (season_id);
CREATE INDEX idx_match_competition ON match (competition_id);
CREATE INDEX idx_match_stadium ON match (stadium_id);
CREATE INDEX idx_match_teams ON match (home_team_id, away_team_id);
CREATE INDEX idx_match_goal_competition ON match_goal (competition_id);
CREATE INDEX idx_match_assist_season ON match_assist (season_id);
CREATE INDEX idx_standing_season ON standing (season_id);
CREATE INDEX idx_season_award_player ON season_award (player_id);
CREATE INDEX idx_team_heir_heir ON team_heir (heir_team_id);
CREATE INDEX idx_squad_player_team_season ON squad_player (team_id, season_id);
CREATE INDEX idx_admin_job_run_last ON admin_job_run (season_id, job_type, requested_at DESC);
CREATE INDEX idx_admin_job_run_last_competition ON admin_job_run (competition_id, requested_at DESC)
    WHERE job_type = 'ingestion';

CREATE UNIQUE INDEX uq_admin_job_run_active_season ON admin_job_run (season_id)
    WHERE job_type = 'season_stats' AND status IN ('queued', 'running');
CREATE UNIQUE INDEX uq_admin_job_run_active_competition ON admin_job_run (competition_id)
    WHERE job_type = 'ingestion' AND status IN ('queued', 'running');
CREATE UNIQUE INDEX uq_admin_job_run_active_stadium_photos ON admin_job_run ((true))
    WHERE job_type = 'stadium_photos' AND status IN ('queued', 'running');
CREATE UNIQUE INDEX uq_admin_job_run_active_broadcasts ON admin_job_run (season_id)
    WHERE job_type = 'broadcasts' AND status IN ('queued', 'running');
CREATE UNIQUE INDEX uq_admin_job_run_active_team_rankings ON admin_job_run ((true))
    WHERE job_type = 'team_rankings' AND status IN ('queued', 'running');
CREATE UNIQUE INDEX uq_admin_job_run_active_player_photos ON admin_job_run ((true))
    WHERE job_type = 'player_photos' AND status IN ('queued', 'running');

-- The admin follows its jobs through Server-Sent Events (GET /api/admin/events):
-- every change to the tables the worker writes progress to sends a NOTIFY on the
-- admin_changes channel (the payload is the table name) and the API turns it into
-- an event. A statement-level trigger sends one notification per statement, so
-- seeding the steps of a run is a single one.

CREATE FUNCTION notify_admin_change() RETURNS trigger AS $$
BEGIN
    PERFORM pg_notify('admin_changes', TG_TABLE_NAME);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_admin_job_run_notify
    AFTER INSERT OR UPDATE ON admin_job_run
    FOR EACH STATEMENT EXECUTE FUNCTION notify_admin_change();

CREATE TRIGGER trg_admin_job_step_notify
    AFTER INSERT OR UPDATE ON admin_job_step
    FOR EACH STATEMENT EXECUTE FUNCTION notify_admin_change();

CREATE TRIGGER trg_stadium_photo_notify
    AFTER INSERT OR UPDATE ON stadium_photo
    FOR EACH STATEMENT EXECUTE FUNCTION notify_admin_change();

-- Seed rows: the only feature flag the admin toggles, the country whose
-- broadcasts are fetched until the admin edits the list, and the heirs of the
-- teams that no longer exist.

INSERT INTO feature_flag (name, enabled) VALUES ('show-upcoming-seasons', false);

INSERT INTO broadcast_country (country_code) VALUES ('BRA');

-- Teams that no longer exist and the one that inherits their matches: the last
-- of BeneficiaryTeamIds in FIFA's GET /teams/{id}?includeInheritance=true
-- (2026-12-22). Extinct youth teams have no heir there.

INSERT INTO team_heir (team_id, heir_team_id) VALUES
    (44023, 43948), -- Germany FR, Germany
    (43975, 1902465), -- Yugoslavia, Serbia
    (1890244, 1902465), -- Serbia and Montenegro, Serbia
    (44026, 43965), -- Soviet Union, Russia
    (20005, 43965), -- CIS, Russia
    (44025, 43995), -- Czechoslovakia, Czechia
    (1887823, 43995), -- RCS, Czechia
    (43890, 20014), -- Zaire, Congo DR
    (1900949, 20014), -- Congo-Kinshasa, Congo DR
    (44031, 43816), -- Dutch East Indies, Indonesia
    (1896932, 43953), -- Irish Free State, Republic of Ireland
    (1896930, 43952), -- Ireland, Northern Ireland
    (1895294, 43845), -- Dahomey, Benin
    (1895300, 43847), -- Upper Volta, Burkina Faso
    (1895298, 43892), -- Rhodesia, Zimbabwe
    (43912, 1895293), -- Netherlands Antilles, Curaçao
    (1951313, 43812), -- Republic of China, China PR
    (1919645, 43813), -- Taiwan, Chinese Taipei
    (43983, 1882637), -- Western Samoa, Samoa
    (1895291, 43829), -- Burma, Myanmar
    (1889915, 43946), -- France B, France
    (1888020, 1882879), -- Germany FR, Germany (women)
    (1889079, 1883727), -- Soviet Union, Russia (women)
    (1887824, 1883727), -- CIS, Russia (women)
    (1887822, 1884878), -- RCS, Czechia (women)
    (1888947, 1885039); -- Western Samoa, Samoa (women)
