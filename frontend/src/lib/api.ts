import { useQueries, useQuery } from '@tanstack/react-query'
import type {
  AwardEntry,
  Broadcast,
  Player,
  PlayerProfile,
  PlayerSeasonStatistics,
  PlayerStatMetric,
  PlayerStatRanking,
  PowerRankingCategory,
  SeasonPowerRanking,
  TeamProfile,
  TeamStatMetric,
  TeamStatRanking,
  Coach,
  CompetitionSummary,
  HeadToHead,
  KnockoutStage,
  GroupStanding,
  ThirdPlaceEntry,
  Match,
  MatchDetails,
  MatchEntry,
  MatchProbability,
  MatchStatistics,
  MatchTimeline,
  SeasonOverview,
  SeasonSummary,
  SeasonTeam,
  StadiumDetails,
  StadiumSummary,
  Squad,
  Team,
  TeamHistory,
  TeamSummary,
  TopAssistEntry,
  TopAttemptEntry,
  TopCardEntry,
  TopSaverEntry,
  TopScorerEntry,
} from './types'

async function get<T>(path: string): Promise<T> {
  const res = await fetch(`/api${path}`)
  if (!res.ok) throw new Error(`${res.status} ${path}`)
  return res.json() as Promise<T>
}

function useGet<T>(key: unknown[], path: string, enabled = true) {
  return useQuery({ queryKey: key, queryFn: () => get<T>(path), enabled })
}

export const useCompetitions = () => useGet<CompetitionSummary[]>(['competitions'], '/competitions')
export const useSeasons = (competitionId: number) =>
  useGet<SeasonSummary[]>(['seasons', competitionId], `/competitions/${competitionId}/seasons`, competitionId > 0)
export const useCompetitionSeasons = (competitionIds: number[], enabled = true) =>
  useQueries({
    queries: competitionIds.map((id) => ({
      queryKey: ['seasons', id],
      queryFn: () => get<SeasonSummary[]>(`/competitions/${id}/seasons`),
      enabled: enabled && id > 0,
    })),
  })
export const useOverview = (id: number) => useGet<SeasonOverview>(['overview', id], `/seasons/${id}/overview`, id > 0)
export const useTopScorers = (id: number, enabled = true) =>
  useGet<TopScorerEntry[]>(['top-scorers', id], `/seasons/${id}/top-scorers`, enabled)
export const useTopAssists = (id: number, enabled = true) =>
  useGet<TopAssistEntry[]>(['top-assists', id], `/seasons/${id}/top-assists`, enabled)
export const useTopAttempts = (id: number, enabled = true) =>
  useGet<TopAttemptEntry[]>(['top-attempts', id], `/seasons/${id}/top-attempts`, enabled)
export const useTopCards = (id: number, enabled = true) =>
  useGet<TopCardEntry[]>(['top-cards', id], `/seasons/${id}/top-cards`, enabled)
export const useTopSavers = (id: number, enabled = true) =>
  useGet<TopSaverEntry[]>(['top-savers', id], `/seasons/${id}/top-savers`, enabled)
export const useSeasonAwards = (id: number) => useGet<AwardEntry[]>(['season-awards', id], `/seasons/${id}/awards`, id > 0)
export const useAwards = () => useGet<AwardEntry[]>(['awards'], '/players/awards')
export const usePlayerSearch = (query: string, enabled = true) => {
  const q = query.trim()
  return useGet<Player[]>(['player-search', q], `/players/search?q=${encodeURIComponent(q)}`, enabled && q.length >= 2)
}
export const usePlayerStatistics = (id: number) =>
  useGet<PlayerSeasonStatistics[]>(['player-statistics', id], `/players/${id}/statistics`, id > 0)
export const usePlayerRankings = (seasonId: number, metrics: PlayerStatMetric[]) =>
  useQueries({
    queries: metrics.map((metric) => ({
      queryKey: ['player-ranking', seasonId, metric],
      queryFn: () => get<PlayerStatRanking>(`/seasons/${seasonId}/player-rankings/${metric}`),
      enabled: seasonId > 0,
    })),
  })
export const useTeamRankings = (seasonId: number, metrics: TeamStatMetric[]) =>
  useQueries({
    queries: metrics.map((metric) => ({
      queryKey: ['team-ranking', seasonId, metric],
      queryFn: () => get<TeamStatRanking>(`/seasons/${seasonId}/team-rankings/${metric}`),
      enabled: seasonId > 0,
    })),
  })
export const useTeamProfiles = (seasonId: number) =>
  useGet<TeamProfile[]>(['team-profiles', seasonId], `/seasons/${seasonId}/team-profiles`, seasonId > 0)
// Keeps the previous category's list while a new one loads, but never across seasons.
export const usePowerRanking = (seasonId: number, category: PowerRankingCategory) =>
  useQuery({
    queryKey: ['power-ranking', seasonId, category],
    queryFn: () => get<SeasonPowerRanking>(`/seasons/${seasonId}/power-ranking?category=${category}`),
    enabled: seasonId > 0,
    placeholderData: (previous, previousQuery) => (previousQuery?.queryKey[1] === seasonId ? previous : undefined),
  })
export const usePlayer = (id: number) => useGet<PlayerProfile>(['player', id], `/players/${id}`, id > 0)
export const useStandings = (id: number) => useGet<GroupStanding[]>(['standings', id], `/seasons/${id}/standings`)
export const useThirdPlace = (id: number) => useGet<ThirdPlaceEntry[]>(['third-place', id], `/seasons/${id}/third-place`)
export const useBracket = (id: number) => useGet<KnockoutStage[]>(['bracket', id], `/seasons/${id}/bracket`)
export const useSeasonTeams = (id: number) => useGet<SeasonTeam[]>(['season-teams', id], `/seasons/${id}/teams`)
export const useStadiums = (id: number) => useGet<StadiumSummary[]>(['stadiums', id], `/seasons/${id}/stadiums`)
export const useStadium = (id: number) => useGet<StadiumDetails>(['stadium', id], `/stadiums/${id}`, id > 0)
export const useMatches = (id: number, teamId?: number, status?: 'Played' | 'ToBePlayed') => {
  const params = new URLSearchParams()
  if (teamId) params.set('team_id', String(teamId))
  if (status) params.set('status', status)
  const qs = params.toString()
  return useGet<MatchEntry[]>(['matches', id, teamId ?? 0, status ?? ''], `/seasons/${id}/matches${qs ? `?${qs}` : ''}`)
}
export const useProbabilities = (id: number, enabled = true) =>
  useGet<MatchProbability[]>(['probabilities', id], `/seasons/${id}/probabilities`, enabled && id > 0)
export const useMatch = (id: number) => useGet<Match>(['match', id], `/matches/${id}`)
export const useMatchDetails = (id: number, enabled = true) => useGet<MatchDetails>(['details', id], `/matches/${id}/details`, enabled)
export const useTimeline = (id: number, enabled = true) => useGet<MatchTimeline>(['timeline', id], `/matches/${id}/timeline`, enabled)
export const useMatchStatistics = (id: number, enabled = true) =>
  useGet<MatchStatistics>(['match-statistics', id], `/matches/${id}/statistics`, enabled)
export const useMatchBroadcasts = (id: number) => useGet<Broadcast[]>(['match-broadcasts', id], `/matches/${id}/broadcasts`, id > 0)
export const useTeam = (id: number) => useGet<Team>(['team', id], `/teams/${id}`, id > 0)
export const useTeams = (filter?: { gender?: number; type?: number; ageType?: number }, enabled = true) => {
  const params = new URLSearchParams()
  if (filter?.gender === 1 || filter?.gender === 2) params.set('gender', String(filter.gender))
  if (filter?.type !== undefined && filter.type >= 0 && filter.type <= 3) params.set('type', String(filter.type))
  if (filter?.ageType !== undefined && filter.ageType >= 1 && filter.ageType <= 14) {
    params.set('age_type', String(filter.ageType))
  }
  const qs = params.toString()
  return useGet<Team[]>(
    ['teams', filter?.gender ?? 'all', filter?.type ?? 'all', filter?.ageType ?? 'all'],
    `/teams${qs ? `?${qs}` : ''}`,
    enabled,
  )
}
export const WORLD_CUP_ID = 17
export const useTeamSummaries = (competitionId = WORLD_CUP_ID, enabled = true) =>
  useGet<TeamSummary[]>(['team-summaries', competitionId], `/teams/summaries?competition_id=${competitionId}`, enabled)
export const useTeamHistory = (teamId: number, competitionId = WORLD_CUP_ID) =>
  useGet<TeamHistory>(
    ['team-history', teamId, competitionId],
    `/teams/${teamId}/history?competition_id=${competitionId}`,
    teamId > 0,
  )
export const useSquad = (teamId: number, seasonId: number) =>
  useGet<Squad>(['squad', teamId, seasonId], `/teams/${teamId}/seasons/${seasonId}/squad`, teamId > 0 && seasonId > 0)
export const useCoaches = (teamId: number, seasonId: number) =>
  useGet<Coach[]>(['coaches', teamId, seasonId], `/teams/${teamId}/seasons/${seasonId}/coaches`, teamId > 0 && seasonId > 0)
export const useHeadToHead = (
  teamId: number,
  opponentId: number,
  opts?: { competitionId?: number; limit?: number },
) => {
  const params = new URLSearchParams()
  if (opts?.competitionId) params.set('competition_id', String(opts.competitionId))
  if (opts?.limit) params.set('limit', String(opts.limit))
  const qs = params.toString()
  return useGet<HeadToHead>(
    ['head-to-head', teamId, opponentId, opts?.competitionId ?? 0, opts?.limit ?? 10],
    `/teams/${teamId}/head-to-head/${opponentId}${qs ? `?${qs}` : ''}`,
    teamId > 0 && opponentId > 0 && teamId !== opponentId,
  )
}
