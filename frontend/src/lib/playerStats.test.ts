import { describe, expect, it } from 'vitest'
import { playerStatTiles } from '@/lib/playerStats'
import type { PlayerSeasonStatistics, Statistic, Team } from '@/lib/types'

const TEAM: Team = {
  team_id: 43946,
  country_code: 'FRA',
  association_code: 'FRA',
  confederation_code: 'UEFA',
  name: 'France',
  display_name: 'France',
  short_name: 'FRA',
  gender: 1,
  type: 0,
  age_type: 7,
}

function seasonStats(statistics: Statistic[], per90?: Statistic[]): PlayerSeasonStatistics {
  return {
    season_id: 255711,
    competition_id: 17,
    year: 2022,
    team: TEAM,
    matches_played: 7,
    minutes_played: 690,
    statistics,
    per_90: per90 ?? null,
  }
}

const OUTFIELD_2022: Statistic[] = [
  { name: 'Goals', value: 8 },
  { name: 'Assists', value: 2 },
  { name: 'AttemptAtGoal', value: 27 },
  { name: 'AttemptAtGoalOnTarget', value: 14 },
  { name: 'Passes', value: 187 },
  { name: 'PassesCompleted', value: 151 },
  { name: 'GoalkeeperSaves', value: 0 },
  { name: 'GoalKicks', value: 0 },
  { name: 'TotalDistance', value: 74300 },
  { name: 'TopSpeed', value: 35.3 },
  { name: 'DefensivePressuresApplied', value: 96 },
]

const OUTFIELD_PER90: Statistic[] = [
  { name: 'Goals', value: 1.04 },
  { name: 'Assists', value: 0.26 },
  { name: 'AttemptAtGoal', value: 3.52 },
  { name: 'AttemptAtGoalOnTarget', value: 1.83 },
  { name: 'Passes', value: 24.39 },
  { name: 'GoalkeeperSaves', value: 0 },
  { name: 'TotalDistance', value: 9691 },
  { name: 'DefensivePressuresApplied', value: 12.52 },
]

describe('playerStatTiles', () => {
  it('omits zero goalkeeper saves for outfield players so the 2-column mobile grid stays balanced at 8 tiles', () => {
    const season = seasonStats(OUTFIELD_2022, OUTFIELD_PER90)

    for (const isGoalkeeper of [false, undefined]) {
      for (const mode of ['total', 'per90'] as const) {
        const labels = playerStatTiles(season, mode, isGoalkeeper).map((t) => t.label)
        expect(labels).toEqual([
          'Gols',
          'Assistências',
          'Chutes no alvo',
          'Passes',
          'Distância',
          'Velocidade máx.',
          'Pressões',
          'Minutos',
        ])
      }
    }
  })

  it('keeps Defesas for goalkeepers even when saves are zero', () => {
    const season = seasonStats([
      ...OUTFIELD_2022,
      { name: 'CleanSheets', value: 0 },
    ])

    const labels = playerStatTiles(season, 'total', true).map((t) => t.label)
    expect(labels).toContain('Defesas')
    expect(labels).toContain('Jogos sem sofrer gol')
  })

  it('keeps Defesas when a player has non-zero saves even before squad position loads', () => {
    const season = seasonStats(
      OUTFIELD_2022.map((s) => (s.name === 'GoalkeeperSaves' ? { name: 'GKSaves', value: 14 } : s)),
      OUTFIELD_PER90.map((s) => (s.name === 'GoalkeeperSaves' ? { name: 'GKSaves', value: 1.83 } : s)),
    )

    expect(playerStatTiles(season, 'total').map((t) => t.label)).toContain('Defesas')
    expect(playerStatTiles(season, 'per90').map((t) => t.label)).toContain('Defesas')
  })

  it('detects a goalkeeper from non-zero goalkeeper activity when squad position is unavailable', () => {
    const season = seasonStats(
      OUTFIELD_2022.map((s) => (s.name === 'GoalKicks' ? { name: 'GoalKicks', value: 12 } : s)),
    )

    expect(playerStatTiles(season, 'total').map((t) => t.label)).toContain('Defesas')
  })

  it('hides zero CleanSheets for outfield players', () => {
    const season = seasonStats([...OUTFIELD_2022, { name: 'CleanSheets', value: 0 }])

    expect(playerStatTiles(season, 'total', false).map((t) => t.label)).not.toContain('Jogos sem sofrer gol')
  })
})
