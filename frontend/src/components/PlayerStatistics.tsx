import { useState } from 'react'
import { Flag } from '@/components/Flag'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useCompetitions, usePlayerStatistics } from '@/lib/api'
import { competitionName, fmtDec, fmtInt, teamName } from '@/lib/format'
import type { PlayerSeasonStatistics, Statistic } from '@/lib/types'

type Mode = 'total' | 'per90'

type Tile = {
  label: string
  value: string
  unit?: string
  note?: string
}

const NO_TEAM = 0
const METERS_PER_KM = 1000

const find = (stats: Statistic[] | null | undefined, ...names: string[]): number | undefined => {
  for (const name of names) {
    const hit = stats?.find((s) => s.name === name)
    if (hit) return hit.value
  }
  return undefined
}

// Builds the tiles of an edition. Each one shows only when FIFA sent the
// metric for that edition (XG does not exist in 2022, saves only for goalkeepers).
function tilesOf(season: PlayerSeasonStatistics, mode: Mode): Tile[] {
  const source = mode === 'per90' ? season.per_90 : season.statistics
  const total = season.statistics
  const per90 = mode === 'per90'
  const count = (v: number) => (per90 ? fmtDec(v, 2) : fmtInt(Math.round(v)))
  const tiles: Tile[] = []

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

  const saves = find(source, 'GoalkeeperSaves', 'GKSaves')
  if (saves !== undefined) tiles.push({ label: 'Defesas', value: count(saves) })

  const cleanSheets = find(source, 'CleanSheets')
  if (cleanSheets !== undefined) tiles.push({ label: 'Jogos sem sofrer gol', value: count(cleanSheets) })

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

export function PlayerStatistics({ playerId }: { playerId: number }) {
  const stats = usePlayerStatistics(playerId)
  const competitions = useCompetitions()
  const [seasonId, setSeasonId] = useState<number | null>(null)
  const [mode, setMode] = useState<Mode>('total')

  if (stats.isLoading) return <Skeleton className="h-56 w-full" />

  const seasons = (stats.data ?? []).filter((s) => s.statistics.length > 0)
  if (seasons.length === 0) return null

  const season = seasons.find((s) => s.season_id === seasonId) ?? seasons[0]
  const competitionNames = new Map((competitions.data ?? []).map((c) => [c.competition_id, competitionName(c.name)]))
  const manyCompetitions = new Set(seasons.map((s) => s.competition_id)).size > 1
  const label = (s: PlayerSeasonStatistics) =>
    manyCompetitions ? `${competitionNames.get(s.competition_id) ?? ''} ${s.year}`.trim() : String(s.year)
  const tiles = tilesOf(season, mode)
  const hasPer90 = (season.per_90?.length ?? 0) > 0

  return (
    <section className="flex flex-col gap-4" aria-labelledby="player-stats-title">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <h2 id="player-stats-title" className="font-display-title text-[32px] leading-none md:text-[40px]">
          Estatísticas por edição
        </h2>
        <div className="flex items-center gap-3">
          {hasPer90 && (
            <Tabs value={mode} onValueChange={(v) => setMode(v as Mode)}>
              <TabsList aria-label="Tipo de valor">
                <TabsTrigger value="total">Total</TabsTrigger>
                <TabsTrigger value="per90">Por 90 min</TabsTrigger>
              </TabsList>
            </Tabs>
          )}
          <Select value={String(season.season_id)} onValueChange={(v) => setSeasonId(Number(v))}>
            <SelectTrigger className="h-10 w-[160px]" aria-label="Edição">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {seasons.map((s) => (
                <SelectItem key={s.season_id} value={String(s.season_id)}>{label(s)}</SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>

      {season.team.team_id !== NO_TEAM && (
        <div className="flex items-center gap-2.5 text-sm text-muted-foreground">
          <Flag code={season.team.country_code} w={24} h={16} />
          <span>
            {teamName(season.team)} · {label(season)} · {season.matches_played} jogos · {fmtInt(Math.round(season.minutes_played))} min
          </span>
        </div>
      )}

      <dl className="grid grid-cols-2 overflow-hidden rounded-[10px] border border-border md:grid-cols-4">
        {tiles.map((t) => (
          <div key={t.label} className="flex flex-col gap-1.5 border-b border-r border-border px-4 py-4 md:px-6 md:py-5">
            <dt className="text-xs font-medium uppercase tracking-[0.08em] text-muted-foreground">{t.label}</dt>
            <dd className="flex flex-col gap-1.5">
              <span className="font-display-title text-[44px] leading-[44px] md:text-[56px] md:leading-[56px]">
                {t.value}
                {t.unit && <span className="ml-1.5 text-lg md:text-2xl">{t.unit}</span>}
              </span>
              {t.note && <span className="font-mono text-xs text-muted-foreground">{t.note}</span>}
            </dd>
          </div>
        ))}
      </dl>
    </section>
  )
}
