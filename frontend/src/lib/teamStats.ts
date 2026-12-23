import { fmtDec, fmtInt } from '@/lib/format'
import type { MatchStatistics } from '@/lib/types'

export type TeamStatRow = {
  key: string
  label: string
  home: number
  away: number
  // Possession only: the share of the match in which neither side had the ball.
  contested?: number
  format: (n: number) => string
}

export type TeamStatRows = {
  general: TeamStatRow[]
  shots: TeamStatRow[]
  // Total of shots of each side, shown beside the shots block.
  attempts?: [number, number]
}

type Def = { key: string; label: string; name: string; format: (n: number) => string; scale?: number }

const count = fmtInt
const percent = (n: number) => `${fmtInt(Math.round(n))}%`
const decimals = (n: number) => fmtDec(n, 2)
const kilometers = (n: number) => `${fmtDec(n, 1)} km`

const POSSESSION = 'Possession'
const ACCURACY = 'pass-accuracy'
const METERS_PER_KILOMETER = 1000

// Rows of the first block, in display order, by the name fdh-api gives the
// metric. Precisão de passe has no name of its own: it is derived from Passes
// and PassesCompleted, right after Passes.
const GENERAL: Def[] = [
  { key: 'possession', label: 'Posse de bola', name: POSSESSION, format: percent },
  { key: 'attempts', label: 'Finalizações', name: 'AttemptAtGoal', format: count },
  { key: 'on-target', label: 'No alvo', name: 'AttemptAtGoalOnTarget', format: count },
  { key: 'xg', label: 'Gols esperados (xG)', name: 'XG', format: decimals },
  { key: 'passes', label: 'Passes', name: 'Passes', format: count },
  { key: ACCURACY, label: 'Precisão de passe', name: ACCURACY, format: percent },
  { key: 'corners', label: 'Escanteios', name: 'Corners', format: count },
  { key: 'fouls', label: 'Faltas cometidas', name: 'FoulsFor', format: count },
  { key: 'offsides', label: 'Impedimentos', name: 'Offsides', format: count },
  { key: 'yellow', label: 'Cartões amarelos', name: 'YellowCards', format: count },
  { key: 'red', label: 'Cartões vermelhos', name: 'RedCards', format: count },
  // TotalDistance is in meters.
  { key: 'distance', label: 'Distância percorrida', name: 'TotalDistance', format: kilometers, scale: 1 / METERS_PER_KILOMETER },
]

const SHOTS: Def[] = [
  { key: 'from-corner', label: 'De escanteio', name: 'AttemptAtGoalFromCorner', format: count },
  { key: 'from-cross', label: 'De cruzamento', name: 'AttemptAtGoalFromCross', format: count },
  { key: 'inside-the-box', label: 'Dentro da área', name: 'AttemptAtGoalInsideThePenaltyArea', format: count },
  { key: 'outside-the-box', label: 'Fora da área', name: 'AttemptAtGoalOutsideThePenaltyArea', format: count },
]

// contestedShare is what the two possessions leave out of 100%, undefined when
// it would read 0%. The fdh-api leaves the contested ball out of both sides
// (5% to 17% of every 2026 match); api.fifa.com's figures already make 100%.
function contestedShare(home?: number, away?: number) {
  if (home === undefined || away === undefined) return undefined
  const share = 100 - home - away
  return Math.round(share) > 0 ? share : undefined
}

// teamStatRows lines up the fdh-api statistics of the match's two teams. A
// metric neither team has (XG in 2022) is left out, one only a side has reads 0
// on the other, and FIFA's team 0 (the contested possession) is not a side.
//
// possession is api.fifa.com's, from the match itself: when present it replaces
// the fdh-api one (the two disagree), so the screen shows one source only. When
// absent (every 2026 match), the fdh-api possession stays.
export function teamStatRows(
  statistics: MatchStatistics,
  homeId: number,
  awayId: number,
  possession?: [number | undefined, number | undefined],
): TeamStatRows {
  const valuesOf = (teamId: number) =>
    new Map(statistics.teams.find((t) => t.team_id === teamId)?.statistics.map((s) => [s.name, s.value]) ?? [])
  const home = valuesOf(homeId)
  const away = valuesOf(awayId)
  if (possession?.[0] !== undefined && possession[1] !== undefined) {
    home.set(POSSESSION, possession[0])
    away.set(POSSESSION, possession[1])
  }

  const accuracy = (values: Map<string, number>) => {
    const passes = values.get('Passes')
    const completed = values.get('PassesCompleted')
    return passes && completed !== undefined ? (completed / passes) * 100 : undefined
  }
  const read = (def: Def, values: Map<string, number>) => (def.name === ACCURACY ? accuracy(values) : values.get(def.name))

  const rowsOf = (defs: Def[]): TeamStatRow[] =>
    defs.flatMap((def) => {
      const h = read(def, home)
      const a = read(def, away)
      if (h === undefined && a === undefined) return []
      const scale = def.scale ?? 1
      const row: TeamStatRow = { key: def.key, label: def.label, home: (h ?? 0) * scale, away: (a ?? 0) * scale, format: def.format }
      if (def.name === POSSESSION) row.contested = contestedShare(h, a)
      // A row of zero red cards says nothing.
      return def.key === 'red' && row.home + row.away === 0 ? [] : [row]
    })

  const attempts = [home.get('AttemptAtGoal'), away.get('AttemptAtGoal')]
  return {
    general: rowsOf(GENERAL),
    shots: rowsOf(SHOTS),
    attempts: attempts[0] !== undefined || attempts[1] !== undefined ? [attempts[0] ?? 0, attempts[1] ?? 0] : undefined,
  }
}
