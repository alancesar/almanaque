import { useState } from 'react'
import { Flag } from '@/components/Flag'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useCompetitions, usePlayerStatistics, useSquad } from '@/lib/api'
import { competitionName, fmtInt, teamName } from '@/lib/format'
import { GOALKEEPER_POSITION, playerStatTiles, type PlayerStatsMode } from '@/lib/playerStats'
import type { PlayerSeasonStatistics } from '@/lib/types'

const NO_TEAM = 0

export function PlayerStatistics({ playerId }: { playerId: number }) {
  const stats = usePlayerStatistics(playerId)
  const competitions = useCompetitions()
  const [seasonId, setSeasonId] = useState<number | null>(null)
  const [mode, setMode] = useState<PlayerStatsMode>('total')

  const seasons = (stats.data ?? []).filter((s) => s.statistics.length > 0)
  const season = seasons.find((s) => s.season_id === seasonId) ?? seasons[0]
  const squad = useSquad(season?.team.team_id ?? NO_TEAM, season?.season_id ?? 0)

  if (stats.isLoading) return <Skeleton className="h-56 w-full" />
  if (!season) return null

  const competitionNames = new Map((competitions.data ?? []).map((c) => [c.competition_id, competitionName(c.name)]))
  const manyCompetitions = new Set(seasons.map((s) => s.competition_id)).size > 1
  const label = (s: PlayerSeasonStatistics) =>
    manyCompetitions ? `${competitionNames.get(s.competition_id) ?? ''} ${s.year}`.trim() : String(s.year)
  const squadPlayer = squad.data?.players.find((p) => p.player_id === playerId)
  const isGoalkeeper = squadPlayer ? squadPlayer.position === GOALKEEPER_POSITION : undefined
  const tiles = playerStatTiles(season, mode, isGoalkeeper)
  const hasPer90 = (season.per_90?.length ?? 0) > 0

  return (
    <section className="flex flex-col gap-4" aria-labelledby="player-stats-title">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <h2 id="player-stats-title" className="font-display-title text-[32px] leading-none md:text-[40px]">
          Estatísticas por edição
        </h2>
        <div className="flex w-full items-center gap-2 md:w-auto md:gap-3">
          {hasPer90 && (
            <Tabs value={mode} onValueChange={(v) => setMode(v as PlayerStatsMode)} className="shrink-0">
              <TabsList aria-label="Tipo de valor">
                <TabsTrigger value="total">Total</TabsTrigger>
                <TabsTrigger value="per90">Por 90 min</TabsTrigger>
              </TabsList>
            </Tabs>
          )}
          <Select value={String(season.season_id)} onValueChange={(v) => setSeasonId(Number(v))}>
            <SelectTrigger className="h-10 min-w-0 flex-1 md:w-[160px] md:flex-none" aria-label="Edição">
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
          <div
            key={t.label}
            className="flex flex-col gap-1.5 border-b border-r border-border px-4 py-4 even:border-r-0 md:px-6 md:py-5 md:even:border-r md:[&:nth-child(4n)]:border-r-0"
          >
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
