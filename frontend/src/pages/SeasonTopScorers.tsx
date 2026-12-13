import { useState } from 'react'
import { useParams } from 'react-router-dom'
import { EditionHeader, useEdition } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { usePlayerRankings, useTopAssists, useTopAttempts, useTopCards, useTopSavers, useTopScorers } from '@/lib/api'
import { fmtDec, fmtInt, teamName } from '@/lib/format'
import type { Player, PlayerStatMetric, PlayerStatRanking, Team } from '@/lib/types'

const ALL = 'all'

type Criterion = 'goals' | 'assists' | 'attempts' | 'cards' | 'saves' | PlayerStatMetric

type RankingRow = {
  player_id: number
  team_id: number
  rank: number
  player: Player
  team: Team
  primary: string | number
  podiumSub: string
  cols: (string | number)[]
}

// Rankings built from the fdh-api statistics. A tab only shows when the
// edition has data for it: XG does not exist before 2026, for instance.
const FDH_CRITERIA: { key: PlayerStatMetric; label: string; title: string; primaryHeader: string; unit: string; decimals: number }[] = [
  { key: 'xg', label: 'xG', title: 'Gols esperados (xG)', primaryHeader: 'xG', unit: '', decimals: 1 },
  { key: 'pressures', label: 'Pressão', title: 'Pressões defensivas', primaryHeader: 'Pressões', unit: '', decimals: 0 },
  { key: 'clean-sheets', label: 'Jogos sem sofrer gol', title: 'Jogos sem sofrer gol', primaryHeader: 'Jogos', unit: '', decimals: 0 },
  { key: 'top-speed', label: 'Velocidade', title: 'Velocidade máxima', primaryHeader: 'km/h', unit: 'km/h', decimals: 1 },
  { key: 'distance', label: 'Distância', title: 'Distância percorrida', primaryHeader: 'km', unit: 'km', decimals: 1 },
]

const FDH_KEYS = FDH_CRITERIA.map((c) => c.key)

const isFdh = (c: Criterion): c is PlayerStatMetric => (FDH_KEYS as string[]).includes(c)

const CRITERIA: { key: Criterion; label: string; title: string; headers: string[]; primaryHeader: string; gridCols: string }[] = [
  {
    key: 'goals',
    label: 'Artilharia',
    title: 'Artilharia',
    headers: ['Jogos', 'Min.', 'Fin.', 'No alvo', 'Assist.'],
    primaryHeader: 'Gols',
    gridCols: 'grid grid-cols-[32px_1fr_64px_64px_64px_64px_72px_72px] items-center gap-2',
  },
  {
    key: 'assists',
    label: 'Assistências',
    title: 'Assistências',
    headers: ['Jogos', 'Min.', 'Gols'],
    primaryHeader: 'Assist.',
    gridCols: 'grid grid-cols-[32px_1fr_64px_64px_64px_72px] items-center gap-2',
  },
  {
    key: 'attempts',
    label: 'Finalizações',
    title: 'Finalizações',
    headers: ['Jogos', 'Min.', 'No alvo', 'Fora', 'Bloq.'],
    primaryHeader: 'Fin.',
    gridCols: 'grid grid-cols-[32px_1fr_64px_64px_72px_64px_64px_72px] items-center gap-2',
  },
  {
    key: 'cards',
    label: 'Cartões',
    title: 'Cartões',
    headers: ['Jogos', 'Min.', 'Am.', '2º Am.', 'Verm.', 'Faltas'],
    primaryHeader: 'Total',
    gridCols: 'grid grid-cols-[32px_1fr_64px_64px_56px_64px_56px_64px_72px] items-center gap-2',
  },
  {
    key: 'saves',
    label: 'Defesas',
    title: 'Defesas',
    headers: ['Jogos', 'Min.', '% Def.'],
    primaryHeader: 'Defesas',
    gridCols: 'grid grid-cols-[32px_1fr_64px_64px_80px_80px] items-center gap-2',
  },
  ...FDH_CRITERIA.map((c) => ({
    key: c.key as Criterion,
    label: c.label,
    title: c.title,
    headers: ['Jogos', 'Min.', 'Por 90'],
    primaryHeader: c.primaryHeader,
    gridCols: 'grid grid-cols-[32px_1fr_64px_64px_64px_72px] items-center gap-2',
  })),
]

const playerName = (p: Player) => p.short_name || p.name
const fmtMin = (n: number) => (n > 0 ? fmtInt(n) : '—')

function fdhRows(criterion: PlayerStatMetric, ranking?: PlayerStatRanking): RankingRow[] {
  const config = FDH_CRITERIA.find((c) => c.key === criterion)
  if (!config || !ranking) return []

  return ranking.entries.map((e) => ({
    player_id: e.player.player_id,
    team_id: e.team.team_id,
    rank: e.rank,
    player: e.player,
    team: e.team,
    primary: fmtDec(e.value, config.decimals),
    podiumSub: `${config.unit ? `${config.unit} · ` : ''}${e.matches_played} jogos`,
    cols: [e.matches_played, fmtMin(e.minutes_played), e.per_90 === undefined ? '—' : fmtDec(e.per_90, 2)],
  }))
}

function Podium({ items }: { items: RankingRow[] }) {
  return (
    <div className="grid grid-cols-3 gap-4">
      {items.map((s) => (
        <div key={s.player_id} className="flex flex-col gap-3 rounded-lg bg-ink p-6 text-white">
          <div className="flex items-center justify-between">
            <span className="rounded-full bg-accent px-2 py-0.5 text-xs font-semibold text-accent-foreground">{s.rank}º</span>
            <Flag code={s.team.country_code} />
          </div>
          <div>
            <div className="font-display-title text-[28px] leading-none">{playerName(s.player)}</div>
            <div className="mt-1 text-xs text-nav-muted">{teamName(s.team)}</div>
          </div>
          <div className="flex items-end justify-between">
            <span className="font-display-title text-[64px] leading-none">{s.primary}</span>
            <span className="text-xs text-nav-muted">{s.podiumSub}</span>
          </div>
        </div>
      ))}
    </div>
  )
}

export default function SeasonTopScorers() {
  const seasonId = Number(useParams().seasonId)
  const { competition } = useEdition(seasonId)
  const [criterion, setCriterion] = useState<Criterion>('goals')
  const [teamId, setTeamId] = useState(ALL)

  const scorers = useTopScorers(seasonId, criterion === 'goals')
  const assists = useTopAssists(seasonId, criterion === 'assists')
  const attempts = useTopAttempts(seasonId, criterion === 'attempts')
  const cards = useTopCards(seasonId, criterion === 'cards')
  const savers = useTopSavers(seasonId, criterion === 'saves')
  const fdh = usePlayerRankings(seasonId, FDH_KEYS)
  const fdhRankings = new Map<PlayerStatMetric, PlayerStatRanking | undefined>(FDH_KEYS.map((k, i) => [k, fdh[i].data]))
  const visibleCriteria = CRITERIA.filter((c) => !isFdh(c.key) || (fdhRankings.get(c.key)?.entries.length ?? 0) > 0)

  const config = CRITERIA.find((c) => c.key === criterion) ?? CRITERIA[0]

  const isLoading =
    (criterion === 'goals' && scorers.isLoading) ||
    (criterion === 'assists' && assists.isLoading) ||
    (criterion === 'attempts' && attempts.isLoading) ||
    (criterion === 'cards' && cards.isLoading) ||
    (criterion === 'saves' && savers.isLoading) ||
    (isFdh(criterion) && fdh[FDH_KEYS.indexOf(criterion)].isLoading)

  const all: RankingRow[] = (() => {
    if (isFdh(criterion)) return fdhRows(criterion, fdhRankings.get(criterion))

    switch (criterion) {
      case 'goals':
        return (scorers.data ?? []).map((s) => ({
          player_id: s.player_id,
          team_id: s.team_id,
          rank: s.rank,
          player: s.player,
          team: s.team,
          primary: s.goals,
          podiumSub: `${s.assists} assist. · ${s.penalty_goals} pên. · ${s.matches_played} jogos`,
          cols: [s.matches_played, fmtMin(s.minutes_played), s.attempts, s.attempts_on_target, s.assists],
        }))
      case 'assists':
        return (assists.data ?? []).map((a) => ({
          player_id: a.player_id,
          team_id: a.team_id,
          rank: a.rank,
          player: a.player,
          team: a.team,
          primary: a.assists,
          podiumSub: `${a.goals} gols · ${a.matches_played} jogos`,
          cols: [a.matches_played, fmtMin(a.minutes_played), a.goals],
        }))
      case 'attempts':
        return (attempts.data ?? []).map((a) => ({
          player_id: a.player_id,
          team_id: a.team_id,
          rank: a.rank,
          player: a.player,
          team: a.team,
          primary: a.attempts,
          podiumSub: `${a.attempts_on_target} no alvo · ${a.attempts_blocked} bloq. · ${a.matches_played} jogos`,
          cols: [a.matches_played, fmtMin(a.minutes_played), a.attempts_on_target, a.attempts_off_target, a.attempts_blocked],
        }))
      case 'cards':
        return (cards.data ?? []).map((c) => {
          const total = c.yellow_cards + c.double_yellow_cards + c.red_cards
          return {
            player_id: c.player_id,
            team_id: c.team_id,
            rank: c.rank,
            player: c.player,
            team: c.team,
            primary: total,
            podiumSub: `${c.red_cards} verm. · ${c.double_yellow_cards} 2º am. · ${c.yellow_cards} am.`,
            cols: [
              c.matches_played,
              fmtMin(c.minutes_played),
              c.yellow_cards,
              c.double_yellow_cards,
              c.red_cards,
              c.fouls_committed,
            ],
          }
        })
      case 'saves':
        return (savers.data ?? []).map((s) => ({
          player_id: s.player_id,
          team_id: s.team_id,
          rank: s.rank,
          player: s.player,
          team: s.team,
          primary: s.saves,
          podiumSub: `${fmtDec(s.saves_rate, 1)}% aproveit. · ${s.matches_played} jogos`,
          cols: [s.matches_played, fmtMin(s.minutes_played), `${fmtDec(s.saves_rate, 1)}%`],
        }))
    }
  })()

  const teams = [...new Map(all.map((s) => [s.team_id, s.team])).values()].sort((a, b) =>
    teamName(a).localeCompare(teamName(b), 'pt-BR'),
  )
  const effectiveTeamId = teamId === ALL || teams.some((t) => String(t.team_id) === teamId) ? teamId : ALL
  const unfiltered = effectiveTeamId === ALL
  const podium = unfiltered ? all.slice(0, 3) : []
  const rows = unfiltered ? all.slice(3, 10) : all.filter((s) => String(s.team_id) === effectiveTeamId)
  const isFemale = competition?.gender === 2 || all[0]?.team.gender === 2

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-8 flex items-center justify-between">
        <div className="flex flex-wrap gap-x-6 gap-y-2 text-sm font-medium" role="tablist" aria-label="Critério">
          {visibleCriteria.map((c) => {
            const active = c.key === criterion
            return (
              <button
                key={c.key}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => setCriterion(c.key)}
                className={`cursor-pointer pb-1 transition-colors ${
                  active ? 'border-b-2 border-foreground text-foreground' : 'text-muted-foreground hover:text-foreground'
                }`}
              >
                {c.label}
              </button>
            )
          })}
        </div>
        <Select value={effectiveTeamId} onValueChange={setTeamId}>
          <SelectTrigger className="h-10 w-[200px]">
            <SelectValue placeholder="Seleção" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>Todas as seleções</SelectItem>
            {teams.map((t) => (
              <SelectItem key={t.team_id} value={String(t.team_id)}>{teamName(t)}</SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="page-x mt-8">
        {isLoading ? (
          <p className="py-12 text-sm text-muted-foreground">Carregando…</p>
        ) : all.length === 0 ? (
          <p className="py-12 text-sm text-muted-foreground">A FIFA não publicou {config.title.toLowerCase()} desta edição.</p>
        ) : (
          <>
            {podium.length > 0 && <Podium items={podium} />}
            {rows.length > 0 && (
              <div className={podium.length > 0 ? 'mt-10' : ''}>
                <SectionHeading title={config.title} note={`${all.length} ${isFemale ? 'jogadoras' : 'jogadores'}`} />
                <div className={`${config.gridCols} border-b border-border py-3 text-xs font-semibold text-muted-foreground`}>
                  <span>#</span>
                  <span>{isFemale ? 'Jogadora' : 'Jogador'}</span>
                  {[...config.headers, config.primaryHeader].map((h) => (
                    <span key={h} className="text-center">{h}</span>
                  ))}
                </div>
                {rows.map((s) => (
                  <div key={s.player_id} className={`${config.gridCols} h-14 border-b border-border text-sm`}>
                    <span className="text-muted-foreground">{s.rank}</span>
                    <span className="flex items-center gap-3">
                      <Flag code={s.team.country_code} />
                      <span>
                        <span className="block font-semibold">{playerName(s.player)}</span>
                        <span className="block text-xs text-muted-foreground">{teamName(s.team)}</span>
                      </span>
                    </span>
                    {s.cols.map((v, i) => (
                      <span key={i} className="text-center text-muted-foreground">{v}</span>
                    ))}
                    <span className="text-center font-display text-xl font-extrabold">{s.primary}</span>
                  </div>
                ))}
              </div>
            )}
          </>
        )}
      </div>
    </main>
  )
}
