import { STATS_SOURCE, type SeasonStats } from '@/lib/api'

export type StatsSourceFilter = 'all' | 'non-fifa' | 'derived' | 'none' | 'fifa'

export function matchesStatsSource(source: number, filter: StatsSourceFilter): boolean {
  switch (filter) {
    case 'all':
      return true
    case 'non-fifa':
      return source !== STATS_SOURCE.fifa
    case 'derived':
      return source === STATS_SOURCE.derived
    case 'none':
      return source !== STATS_SOURCE.fifa && source !== STATS_SOURCE.derived
    case 'fifa':
      return source === STATS_SOURCE.fifa
  }
}

export function matchesSeasonQuery(season: SeasonStats, search: string): boolean {
  const query = search.trim().toLowerCase()
  if (!query) return true

  return (
    season.competition_name.toLowerCase().includes(query) ||
    season.season_name.toLowerCase().includes(query) ||
    String(season.season_id).includes(query)
  )
}

export function filterSeasonStats(
  seasons: readonly SeasonStats[],
  search: string,
  sourceFilter: StatsSourceFilter,
): SeasonStats[] {
  return seasons.filter(
    (season) => matchesSeasonQuery(season, search) && matchesStatsSource(season.stats_source, sourceFilter),
  )
}

export function countSeasonStatsBySource(
  seasons: readonly SeasonStats[],
): Record<StatsSourceFilter, number> {
  const counts: Record<StatsSourceFilter, number> = {
    all: seasons.length,
    'non-fifa': 0,
    derived: 0,
    none: 0,
    fifa: 0,
  }

  for (const season of seasons) {
    if (season.stats_source === STATS_SOURCE.fifa) {
      counts.fifa += 1
    } else if (season.stats_source === STATS_SOURCE.derived) {
      counts.derived += 1
      counts['non-fifa'] += 1
    } else {
      counts.none += 1
      counts['non-fifa'] += 1
    }
  }

  return counts
}

export function needsStatsRecompute(
  season: Pick<SeasonStats, 'stats_source' | 'stats_matches_played' | 'played_matches'>,
): boolean {
  if (!(season.played_matches > 0)) return false
  if (season.stats_source === STATS_SOURCE.fifa) return false
  if (season.stats_source === STATS_SOURCE.derived) {
    return season.stats_matches_played < season.played_matches
  }

  return true
}
