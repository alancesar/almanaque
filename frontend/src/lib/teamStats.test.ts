import { describe, expect, it } from 'vitest'
import { teamStatRows } from '@/lib/teamStats'
import type { MatchStatistics } from '@/lib/types'

const HOME = 43969
const AWAY = 43922

function statistics(home: Record<string, number>, away: Record<string, number>): MatchStatistics {
  const team = (team_id: number, values: Record<string, number>) => ({
    team_id,
    statistics: Object.entries(values).map(([name, value]) => ({ name, value })),
  })
  return { match_id: 1, teams: [team(HOME, home), team(AWAY, away)], players: [], power_ranking: { entries: [] } } as MatchStatistics
}

const row = (stats: MatchStatistics, key: string, possession?: [number, number]) =>
  teamStatRows(stats, HOME, AWAY, possession).general.find((r) => r.key === key)

describe('teamStatRows contested possession', () => {
  it('is what the two sides leave out of 100% (2026 final)', () => {
    expect(row(statistics({ Possession: 60.17 }, { Possession: 32.46 }), 'possession')?.contested).toBeCloseTo(7.37)
  })

  it('is absent when the two sides already make 100% (api.fifa.com, 2022 final)', () => {
    const stats = statistics({ Possession: 46.5 }, { Possession: 40.6 })
    expect(row(stats, 'possession', [51.878418, 48.121582])?.contested).toBeUndefined()
  })

  it('is absent when it would read 0%', () => {
    expect(row(statistics({ Possession: 60 }, { Possession: 39.6 }), 'possession')?.contested).toBeUndefined()
  })

  it('is absent when a side has no possession figure', () => {
    expect(row(statistics({ Possession: 60 }, { Passes: 10 }), 'possession')?.contested).toBeUndefined()
  })

  it('does not apply to the other percentage, pass accuracy', () => {
    const stats = statistics({ Passes: 100, PassesCompleted: 50 }, { Passes: 100, PassesCompleted: 30 })
    expect(row(stats, 'pass-accuracy')).toMatchObject({ home: 50, away: 30 })
    expect(row(stats, 'pass-accuracy')?.contested).toBeUndefined()
  })
})
