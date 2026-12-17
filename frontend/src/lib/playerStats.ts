import { fmtDec, fmtInt } from '@/lib/format'
import type { PlayerSeasonStatistics, Statistic } from '@/lib/types'

export type PlayerStatsMode = 'total' | 'per90'

export type PlayerStatTile = {
  label: string
  value: string
  unit?: string
  note?: string
}

export const GOALKEEPER_POSITION = 0
const METERS_PER_KM = 1000

const find = (stats: Statistic[] | null | undefined, ...names: string[]): number | undefined => {
  for (const name of names) {
    const hit = stats?.find((s) => s.name === name)
    if (hit) return hit.value
  }
  return undefined
}

// FIFA sends GoalkeeperSaves: 0 for every outfield player in fdh-api, so when
// the squad position is not available we look for non-zero goalkeeper activity.
function hasGoalkeeperActivity(stats: Statistic[]): boolean {
  return (
    (find(stats, 'GoalkeeperSaves', 'GKSaves') ?? 0) > 0 ||
    (find(stats, 'GoalKicks') ?? 0) > 0 ||
    (find(stats, 'GoalkeeperDefensiveActionsInsidePenaltyArea') ?? 0) > 0 ||
    (find(stats, 'GoalkeeperDefensiveActionsOutsidePenaltyArea') ?? 0) > 0 ||
    (find(stats, 'GoalkeeperGoalPreventions') ?? 0) > 0
  )
}

// Builds the tiles of an edition. Each one shows only when FIFA sent the
// metric for that edition (XG does not exist in 2022); goalkeeper metrics are
// hidden for outfield players unless they actually recorded a non-zero value.
export function playerStatTiles(
  season: PlayerSeasonStatistics,
  mode: PlayerStatsMode,
  isGoalkeeper?: boolean,
): PlayerStatTile[] {
  const source = mode === 'per90' ? season.per_90 : season.statistics
  const total = season.statistics
  const per90 = mode === 'per90'
  const count = (v: number) => (per90 ? fmtDec(v, 2) : fmtInt(Math.round(v)))
  const keeper = isGoalkeeper ?? hasGoalkeeperActivity(total)
  const tiles: PlayerStatTile[] = []

  const goals = find(source, 'Goals')
  if (goals !== undefined) {
    const xg = find(source, 'XG')
    tiles.push({
      label: 'Gols',
      value: count(goals),
      note: xg === undefined ? undefined : `xG ${fmtDec(xg, 1)} · ${goals - xg >= 0 ? '+' : '−'}${fmtDec(Math.abs(goals - xg), 1)} vs. esperado`,
    })
  }

  const assists = find(source, 'Assists')
  if (assists !== undefined) tiles.push({ label: 'Assistências', value: count(assists) })

  const onTarget = find(source, 'AttemptAtGoalOnTarget')
  if (onTarget !== undefined) {
    const attempts = find(source, 'AttemptAtGoal')
    tiles.push({
      label: 'Chutes no alvo',
      value: count(onTarget),
      note: attempts === undefined ? undefined : `de ${count(attempts)} finalizações`,
    })
  }

  const passes = find(source, 'Passes')
  if (passes !== undefined) {
    const done = find(total, 'PassesCompleted')
    const all = find(total, 'Passes')
    tiles.push({
      label: 'Passes',
      value: count(passes),
      note: done !== undefined && all ? `${fmtInt(Math.round((done / all) * 100))}% certos` : undefined,
    })
  }

  const totalSaves = find(total, 'GoalkeeperSaves', 'GKSaves')
  const saves = find(source, 'GoalkeeperSaves', 'GKSaves')
  if (saves !== undefined && (keeper || (totalSaves ?? 0) > 0)) {
    tiles.push({ label: 'Defesas', value: count(saves) })
  }

  const totalCleanSheets = find(total, 'CleanSheets')
  const cleanSheets = find(source, 'CleanSheets')
  if (cleanSheets !== undefined && (keeper || (totalCleanSheets ?? 0) > 0)) {
    tiles.push({ label: 'Jogos sem sofrer gol', value: count(cleanSheets) })
  }

  const distance = find(source, 'TotalDistance')
  if (distance !== undefined) tiles.push({ label: 'Distância', value: fmtDec(distance / METERS_PER_KM, 1), unit: 'km' })

  const speed = find(total, 'TopSpeed')
  if (speed !== undefined) tiles.push({ label: 'Velocidade máx.', value: fmtDec(speed, 1), unit: 'km/h', note: 'pico da edição' })

  const pressures = find(source, 'DefensivePressuresApplied')
  if (pressures !== undefined) tiles.push({ label: 'Pressões', value: count(pressures) })

  tiles.push({
    label: 'Minutos',
    value: fmtInt(Math.round(season.minutes_played)),
    note: `${season.matches_played} ${season.matches_played === 1 ? 'jogo' : 'jogos'}`,
  })

  return tiles
}
