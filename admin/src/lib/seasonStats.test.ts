import { describe, expect, it } from 'vitest'

import { STATS_SOURCE, type SeasonStats } from '@/lib/api'
import {
  countSeasonStatsBySource,
  filterSeasonStats,
  matchesStatsSource,
  needsStatsRecompute,
  type StatsSourceFilter,
} from '@/lib/seasonStats'

function makeSeason(overrides: Partial<SeasonStats> & Pick<SeasonStats, 'season_id' | 'stats_source'>): SeasonStats {
  return {
    season_name: `Edição ${overrides.season_id}`,
    competition_id: 1,
    competition_name: 'Copa do Mundo',
    stats_matches_played: overrides.stats_source === STATS_SOURCE.none ? 0 : 64,
    played_matches: 64,
    scorers_fifa: 0,
    scorers_derived: 0,
    last_run: null,
    ...overrides,
  }
}

describe('matchesStatsSource', () => {
  const cases: { filter: StatsSourceFilter; expected: Record<'none' | 'fifa' | 'derived' | 'unknown', boolean> }[] = [
    { filter: 'all', expected: { none: true, fifa: true, derived: true, unknown: true } },
    { filter: 'non-fifa', expected: { none: true, fifa: false, derived: true, unknown: true } },
    { filter: 'derived', expected: { none: false, fifa: false, derived: true, unknown: false } },
    { filter: 'none', expected: { none: true, fifa: false, derived: false, unknown: true } },
    { filter: 'fifa', expected: { none: false, fifa: true, derived: false, unknown: false } },
  ]

  for (const { filter, expected } of cases) {
    it(`matches ${filter} filter accurately`, () => {
      expect(matchesStatsSource(STATS_SOURCE.none, filter)).toBe(expected.none)
      expect(matchesStatsSource(STATS_SOURCE.fifa, filter)).toBe(expected.fifa)
      expect(matchesStatsSource(STATS_SOURCE.derived, filter)).toBe(expected.derived)
      expect(matchesStatsSource(99, filter)).toBe(expected.unknown)
    })
  }
})

describe('filterSeasonStats', () => {
  const seasons: SeasonStats[] = [
    makeSeason({
      season_id: 1001,
      competition_name: 'Copa do Mundo',
      season_name: 'Catar 2022',
      stats_source: STATS_SOURCE.fifa,
    }),
    makeSeason({
      season_id: 1002,
      competition_name: 'Copa do Mundo',
      season_name: 'EUA/Canadá/México 2026',
      stats_source: STATS_SOURCE.derived,
    }),
    makeSeason({
      season_id: 1003,
      competition_name: 'Copa do Mundo Feminina',
      season_name: 'Brasil 2027',
      stats_source: STATS_SOURCE.none,
    }),
    makeSeason({
      season_id: 2001,
      competition_name: 'Copa Sub-20',
      season_name: 'Chile 2025',
      stats_source: STATS_SOURCE.derived,
    }),
  ]

  it('returns only derived and empty seasons for non-fifa filter', () => {
    const result = filterSeasonStats(seasons, '', 'non-fifa')
    expect(result.map((s) => s.season_id)).toEqual([1002, 1003, 2001])
  })

  it('isolates derived, none, and fifa buckets individually', () => {
    expect(filterSeasonStats(seasons, '', 'derived').map((s) => s.season_id)).toEqual([1002, 2001])
    expect(filterSeasonStats(seasons, '', 'none').map((s) => s.season_id)).toEqual([1003])
    expect(filterSeasonStats(seasons, '', 'fifa').map((s) => s.season_id)).toEqual([1001])
    expect(filterSeasonStats(seasons, '', 'all').map((s) => s.season_id)).toEqual([1001, 1002, 1003, 2001])
  })

  it('composes text search (competition, season, or ID) with source filter', () => {
    expect(filterSeasonStats(seasons, '  copa do mundo  ', 'non-fifa').map((s) => s.season_id)).toEqual([1002, 1003])
    expect(filterSeasonStats(seasons, 'catar', 'non-fifa')).toEqual([])
    expect(filterSeasonStats(seasons, 'catar', 'fifa').map((s) => s.season_id)).toEqual([1001])
    expect(filterSeasonStats(seasons, '2001', 'derived').map((s) => s.season_id)).toEqual([2001])
  })
})

describe('countSeasonStatsBySource', () => {
  it('returns zeroes for an empty list', () => {
    expect(countSeasonStatsBySource([])).toEqual({
      all: 0,
      'non-fifa': 0,
      derived: 0,
      none: 0,
      fifa: 0,
    })
  })

  it('counts fifa, derived, empty/unknown, and combined non-fifa buckets', () => {
    const seasons = [
      makeSeason({ season_id: 1, stats_source: STATS_SOURCE.fifa }),
      makeSeason({ season_id: 2, stats_source: STATS_SOURCE.fifa }),
      makeSeason({ season_id: 3, stats_source: STATS_SOURCE.derived }),
      makeSeason({ season_id: 4, stats_source: STATS_SOURCE.none }),
      makeSeason({ season_id: 5, stats_source: 99 }),
    ]

    expect(countSeasonStatsBySource(seasons)).toEqual({
      all: 5,
      'non-fifa': 3,
      derived: 1,
      none: 2,
      fifa: 2,
    })
  })
})

describe('needsStatsRecompute', () => {
  it('flags empty seasons that already have played matches', () => {
    expect(
      needsStatsRecompute(
        makeSeason({ season_id: 285023, stats_source: STATS_SOURCE.none, stats_matches_played: 0, played_matches: 104 }),
      ),
    ).toBe(true)
  })

  it('does not flag upcoming seasons with no played matches or missing counts', () => {
    expect(
      needsStatsRecompute(
        makeSeason({ season_id: 2027, stats_source: STATS_SOURCE.none, stats_matches_played: 0, played_matches: 0 }),
      ),
    ).toBe(false)
    expect(
      needsStatsRecompute({
        stats_source: STATS_SOURCE.none,
        stats_matches_played: undefined as unknown as number,
        played_matches: undefined as unknown as number,
      }),
    ).toBe(false)
  })

  it('flags derived seasons whose stored match count lags behind played matches', () => {
    expect(
      needsStatsRecompute(
        makeSeason({ season_id: 285023, stats_source: STATS_SOURCE.derived, stats_matches_played: 40, played_matches: 104 }),
      ),
    ).toBe(true)
    expect(
      needsStatsRecompute(
        makeSeason({ season_id: 285023, stats_source: STATS_SOURCE.derived, stats_matches_played: 104, played_matches: 104 }),
      ),
    ).toBe(false)
  })

  it('never flags seasons with official FIFA statistics', () => {
    expect(
      needsStatsRecompute(
        makeSeason({ season_id: 255711, stats_source: STATS_SOURCE.fifa, stats_matches_played: 64, played_matches: 64 }),
      ),
    ).toBe(false)
    expect(
      needsStatsRecompute(
        makeSeason({ season_id: 1938, stats_source: STATS_SOURCE.fifa, stats_matches_played: 18, played_matches: 19 }),
      ),
    ).toBe(false)
  })
})
