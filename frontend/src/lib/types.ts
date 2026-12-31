// Mirrors pkg/football JSON (snake_case, enums as numbers).

export type Team = {
  team_id: number
  country_code: string
  association_code: string
  confederation_code: string
  name: string
  display_name: string
  short_name: string
  gender: number
  type: number
  age_type: number
}

export type Country = {
  country_code: string
  name: string
  alias: string
  iso_2_code: string
  iso_3_code: string
}

export type CompetitionSummary = {
  competition_id: number
  name: string
  gender: number
  age_type: number
  seasons: number
  matches: number
  goals: number
}

export type Season = {
  season_id: number
  competition_id: number
  name: string
  abbreviation: string
  start_date: string
  end_date: string
}

export type SeasonSummary = Season & {
  champion: Team | null
  hosts: Country[]
  // true while the season has not started (calendar published, nothing played).
  upcoming?: boolean
}

export type SeasonStats = {
  avg_attendance: number
  goals_per_match: number
  goals_scored: number
  matches_played: number
  qualified_teams: number
}

export type Stage = {
  stage_id: number
  season_id: number
  name: string
  start_date: string
  end_date: string
  type: number // 0 Knockout, 1 GroupStage, 2 League
  order: number
}

export type Group = {
  group_id: number
  stage_id: number
  name: string
  order: number
}

export type SeasonOverview = {
  season: Season
  stats?: SeasonStats
  total_attendance: number
  stages: Stage[]
}

export type Player = {
  player_id: number
  name: string
  short_name: string
}

export type TopScorerEntry = {
  player_id: number
  team_id: number
  rank: number
  matches_played: number
  minutes_played: number
  goals: number
  assists: number
  penalty_goals: number
  attempts: number
  attempts_on_target: number
  player: Player
  team: Team
}

export type TopAssistEntry = {
  player_id: number
  team_id: number
  rank: number
  matches_played: number
  minutes_played: number
  goals: number
  assists: number
  player: Player
  team: Team
}

export type TopAttemptEntry = {
  player_id: number
  team_id: number
  rank: number
  matches_played: number
  minutes_played: number
  attempts: number
  attempts_on_target: number
  attempts_off_target: number
  attempts_woodwork: number
  attempts_blocked: number
  player: Player
  team: Team
}

export type TopCardEntry = {
  player_id: number
  team_id: number
  rank: number
  matches_played: number
  minutes_played: number
  yellow_cards: number
  double_yellow_cards: number
  red_cards: number
  fouls_committed: number
  fouls_suffered: number
  player: Player
  team: Team
}

export type TopSaverEntry = {
  player_id: number
  team_id: number
  rank: number
  matches_played: number
  minutes_played: number
  saves: number
  saves_rate: number
  player: Player
  team: Team
}

export type AwardEntry = {
  season_id: number
  kind: number
  player_id: number
  team_id: number
  position: number
  competition_id: number
  year: number
  player: Player
  team: Team
}

export type Statistic = { name: string; value: number }

export type PowerRankingEntry = {
  player_id: number
  team_id: number
  category: 'attacking' | 'defensive' | 'creativity' | 'in_possession' | 'defending_the_goal'
  score: number
  rank: number
  rank_change?: number
  rank_within_team?: number
}

export type MatchStatistics = {
  match_id: number
  teams: { team_id: number; statistics: Statistic[] }[]
  players: { player_id: number; statistics: Statistic[] }[]
  power_ranking: { entries: PowerRankingEntry[] }
}

export type Broadcast = {
  match_id: number
  country_code: string
  channel_id: number
  name: string
  logo_url: string
  url: string
}

export type PlayerSeasonStatistics = {
  season_id: number
  competition_id: number
  year: number
  team: Team
  matches_played: number
  minutes_played: number
  statistics: Statistic[]
  per_90: Statistic[] | null
}

export type PlayerStatMetric = 'xg' | 'pressures' | 'clean-sheets' | 'top-speed' | 'distance'

export type PlayerStatRankingEntry = {
  rank: number
  player: Player
  team: Team
  matches_played: number
  minutes_played: number
  value: number
  per_90?: number
}

export type PlayerStatRanking = {
  metric: PlayerStatMetric
  unit: 'count' | 'km' | 'km/h'
  entries: PlayerStatRankingEntry[]
}

export type TeamStatMetric = 'xg' | 'distance' | 'possession' | 'goals-conceded'

export type TeamStatRankingEntry = {
  rank: number
  team: Team
  matches_played: number
  // What the ranking orders by, in the metric's unit (a per-match average when `per_match`).
  value: number
  // Season total, only for a per-match metric.
  total?: number
}

export type TeamStatRanking = {
  metric: TeamStatMetric
  unit: 'count' | 'km' | '%'
  per_match: boolean
  entries: TeamStatRankingEntry[]
}

// A team's tactical profile in one edition (GET /seasons/{id}/team-profiles). The metric keys are open
// (the API adds one without a frontend release), so they are plain strings; only the groups are fixed.
export type TeamProfileGroup = 'threat' | 'physical' | 'linebreaks' | 'phases'

export type TeamProfileMetric = {
  key: string
  group: TeamProfileGroup
  // 'score' is FIFA's undocumented unit (phases of play, threat): only the order between teams means something.
  unit: 'count' | 'km' | '%' | 'score'
  // The value is a per-match average, with the season total in `total`; false for an average such as the pitch control.
  per_match: boolean
  value: number
  total?: number
  // Place among the `of` teams the edition has the metric for (1 is the highest value, not necessarily the best).
  rank: number
  of: number
}

export type TeamProfile = {
  team: Team
  matches_played: number
  // Only the metrics the edition has data for, in the API's display order.
  metrics: TeamProfileMetric[]
}

export type PowerRankingCategory = 'attacking' | 'defensive' | 'creativity' | 'in_possession' | 'defending_the_goal'

export type SeasonPowerRankingEntry = {
  rank: number
  player: Player
  team: Team
  score: number
  rank_change?: number
}

export type SeasonPowerRanking = {
  category: PowerRankingCategory
  entries: SeasonPowerRankingEntry[]
}

// Of a Wikimedia Commons photo. The author is missing when unknown, and the license's URL when it
// has no text to link to ("Public domain").
export type PhotoCredit = {
  author?: string
  source_url: string
  license: string
  license_url?: string
}

export type PlayerProfile = {
  // full_name is missing when unknown.
  player: Player & { birth_date: string; full_name?: string }
  awards: AwardEntry[]
  // Missing when the photo is FIFA's or there is none.
  photo_credit?: PhotoCredit
}

// football.CoachRole: 0 manager, 1 assistant (FIFA also has 9999, unknown).
export type Coach = {
  coach_id: number
  season_id: number
  team_id: number
  name: string
  birth_date: string
  country_code: string
  role: number
  join_date: string
}

export type Score = { home: number; away: number }

export type Location = { latitude: number; longitude: number }

export type Stadium = {
  stadium_id: number
  name: string
  city_id: number
  // Where the stadium is; absent when it has no city. city_name often arrives in upper case.
  city_name?: string
  country_code?: string
  country_name?: string
  capacity?: number
  opened_year?: number
  location?: Location
  photo_url?: string
  // Missing when there is no photo.
  photo_credit?: PhotoCredit
}

export type Match = {
  match_id: number
  competition_id: number
  season_id: number
  stage_id: number
  group_id?: number | null
  attendance: number
  date: string
  local_date: string
  home_team: { team_id: number; tactics?: string }
  away_team: { team_id: number; tactics?: string }
  regular_score: Score
  penalty_shootout_score?: Score | null
  stadium: Stadium
  winner_id?: number | null
  place_holder_home?: string
  place_holder_away?: string
  match_status: number
  result_type: number
  match_number: number
  // api.fifa.com's ball possession, a percentage (0-100); absent when FIFA sent none.
  home_possession?: number
  away_possession?: number
}

export type MatchProbability = {
  match_id: number
  home: number
  draw: number
  away: number
}

export type MatchEntry = Match & {
  home: Team
  away: Team
  stage: Stage
  group?: Group | null
}

export type StandingEntry = {
  team_id: number
  position: number
  played: number
  won: number
  drawn: number
  lost: number
  goals_for: number
  goals_against: number
  goal_difference: number
  points: number
  qualification_status: string
  team: Team
}

export type GroupStanding = { group: Group; entries: StandingEntry[] }

// A line of the ranking of third-placed teams: position is the rank among the thirds.
export type ThirdPlaceEntry = StandingEntry & { group: Group }

export type KnockoutStage = { stage: Stage; matches: Match[] }

export type SquadPlayer = Player & {
  team_id: number
  jersey_num: number | null
  position: number
  goals: number
  captain: boolean
}

export type Squad = { players: SquadPlayer[] }

export type PlayerDetails = {
  player_id: number
  order: number
  shirt_number: number
  status: number // 1 Start, 2 Sub
  captain: boolean
  position: number
  lineup_x: number
  lineup_y: number
}

export type GoalDetails = {
  team_id: number
  player_id: number
  order: number
  type: number // 1 Penalty, 2 Goal, 3 Own, 4 SecondPenalty
  minute: string
  period: number
}

export type BookingDetails = {
  team_id: number
  player_id: number | null
  order: number
  card: number
  minute: string
  period: number
}

export type SubstitutionDetails = {
  team_id: number
  player_off_id: number
  player_on_id: number | null
  order: number
  minute: string
  period: number
}

export type TeamSheet = {
  team_id: number
  players: PlayerDetails[]
  goals: GoalDetails[]
  bookings: BookingDetails[]
  substitutions: SubstitutionDetails[]
}

export type MatchDetails = {
  match_id: number
  home_team: TeamSheet
  away_team: TeamSheet
}

export type MatchPenalty = {
  order: number
  team_id: number
  player_id: number
  outcome: number // 41 Scored, 46 bar, 51 post, 60 saved, 65 off target
  minute: string
  period: number
  shootout_score: Score
}

export type MatchAssist = {
  team_id: number
  scorer_id: number
  assist_player_id: number
  minute: string
  period: number
}

export type MatchTimeline = {
  penalties: MatchPenalty[] | null
  assists: MatchAssist[] | null
}

export type SeasonTeam = Team & {
  group_id?: number
  position: number
  played: number
  won: number
  drawn: number
  lost: number
  goals_for: number
  goals_against: number
  points: number
  champion: boolean
}

export type StadiumSummary = Stadium & {
  matches: number
  total_attendance: number
  average_attendance: number
}

export type StadiumSeason = {
  season_id: number
  competition_id: number
  name: string
  start_date: string
  matches: number
  total_attendance: number
}

export type StadiumDetails = StadiumSummary & { seasons: StadiumSeason[] }

export type HeadToHeadMatch = Match & {
  competition_name: string
  season_name: string
  stage_name: string
  home_team_name: string
  away_team_name: string
  // Of the team that played, which can be one a side inherited (FRG for Germany).
  home_country_code: string
  away_country_code: string
}

export type HeadToHeadSide = {
  team: Team
  wins: number
  penalty_shootout_wins: number
  goals_for: number
  goals_against: number
  clean_sheets: number
  form: ('W' | 'D' | 'L')[]
  biggest_win?: HeadToHeadMatch | null
}

export type HeadToHeadCompetition = {
  competition_id: number
  name: string
  matches_played: number
  team_a_wins: number
  team_b_wins: number
  draws: number
  team_a_goals: number
  team_b_goals: number
}

export type HeadToHeadTopScorer = {
  player: Player
  team_id: number
  goals: number
}

export type HeadToHead = {
  team_a: HeadToHeadSide
  team_b: HeadToHeadSide
  matches_played: number
  draws: number
  total_goals: number
  goals_per_match: number
  biggest_win?: HeadToHeadMatch | null
  first_match?: HeadToHeadMatch | null
  last_match?: HeadToHeadMatch | null
  recent_matches: HeadToHeadMatch[]
  competitions: HeadToHeadCompetition[]
  top_scorers: HeadToHeadTopScorer[]
}

export type TeamRecord = {
  played: number
  won: number
  drawn: number
  lost: number
  goals_for: number
  goals_against: number
  points: number
}

export type TeamSummary = Team &
  TeamRecord & {
    editions: number
    titles: number
    last_title_year: number
  }

export type TeamEdition = TeamRecord & {
  // Who played it: West Germany in 1974, for Germany.
  team: Team
  season_id: number
  year: number
  hosts: Country[]
  stage: string
  champion: boolean
  runner_up: boolean
}

export type TeamHistory = TeamSummary & { seasons: TeamEdition[] }
