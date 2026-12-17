import { useState } from 'react'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { fmtDec, fmtInt } from '@/lib/format'
import type { MatchStatistics, PowerRankingEntry, Statistic } from '@/lib/types'

type Names = Map<number, { name: string; short: string; number: number | null; position: number }>

type Props = {
  statistics: MatchStatistics
  names: Names
  teams: { id: number; code?: string }[]
}

type Column = { label: string; value: (s: Statistic[]) => string | undefined }

const TOP = 5
const METERS_PER_KM = 1000

const CATEGORY_LABEL: Record<PowerRankingEntry['category'], string> = {
  attacking: 'Ataque',
  defensive: 'Defesa',
  creativity: 'Criação',
  in_possession: 'Com a bola',
  defending_the_goal: 'Defesa do gol',
}

// The largest value among the names FIFA may send a metric under.
const find = (stats: Statistic[], ...names: string[]): number | undefined => {
  let best: number | undefined
  for (const name of names) {
    const hit = stats.find((s) => s.name === name)
    if (hit && (best === undefined || hit.value > best)) best = hit.value
  }
  return best
}

const plain = (fmt: (n: number) => string, ...names: string[]) => (s: Statistic[]) => {
  const v = find(s, ...names)
  return v === undefined ? undefined : fmt(v)
}

const ratio = (total: string, part: string, join: (part: string, total: string) => string) => (s: Statistic[]) => {
  const t = find(s, total)
  if (t === undefined) return undefined
  const p = find(s, part)
  return p === undefined ? fmtInt(t) : join(fmtInt(p), fmtInt(t))
}

const COLUMNS: Column[] = [
  { label: 'Dist. (km)', value: plain((v) => fmtDec(v / METERS_PER_KM, 1), 'TotalDistance') },
  { label: 'Sprints', value: plain(fmtInt, 'Sprints') },
  { label: 'Vel. máx. (km/h)', value: plain((v) => fmtDec(v, 1), 'TopSpeed') },
  { label: 'Finalizações', value: ratio('AttemptAtGoal', 'AttemptAtGoalOnTarget', (p, t) => `${t} (${p} no alvo)`) },
  { label: 'Passes', value: ratio('Passes', 'PassesCompleted', (p, t) => `${p}/${t}`) },
  { label: 'Defesas', value: plain(fmtInt, 'GoalkeeperSaves', 'GKSaves') },
]

// Each player's best position among the categories FIFA scored them on.
function bestOnPitch(entries: PowerRankingEntry[]): PowerRankingEntry[] {
  const best = new Map<number, PowerRankingEntry>()
  for (const e of entries) {
    const cur = best.get(e.player_id)
    if (!cur || e.rank < cur.rank || (e.rank === cur.rank && e.score > cur.score)) best.set(e.player_id, e)
  }
  return [...best.values()].sort((a, b) => a.rank - b.rank || b.score - a.score).slice(0, TOP)
}

export function MatchHighlights({ statistics, names, teams }: Props) {
  const [teamId, setTeamId] = useState(teams[0]?.id ?? 0)
  const entries = statistics.power_ranking.entries
  const top = bestOnPitch(entries)
  const codeOf = (id: number) => teams.find((t) => t.id === id)?.code
  const teamOf = new Map(entries.map((e) => [e.player_id, e.team_id]))
  const rows = statistics.players
    .filter((p) => teamOf.get(p.player_id) === teamId)
    .map((p) => ({ id: p.player_id, cells: COLUMNS.map((c) => c.value(p.statistics)), minutes: find(p.statistics, 'TimePlayed') ?? 0 }))
    .sort((a, b) => b.minutes - a.minutes)
  const visible = COLUMNS.map((_, i) => rows.some((r) => r.cells[i] !== undefined))

  return (
    <section className="flex min-w-0 flex-col gap-8">
      {top.length > 0 && (
        <div className="min-w-0">
          <SectionHeading title="Melhores em campo" note={<span className="hidden sm:inline">Ranking de desempenho da FIFA</span>} />
          <ol className="mt-2">
            {top.map((e, i) => (
              <li key={e.player_id} className="flex min-h-12 items-center gap-3 border-b border-border text-sm">
                <span className="w-5 font-mono text-xs text-muted-foreground">{i + 1}</span>
                {codeOf(e.team_id) ? <Flag code={codeOf(e.team_id)!} w={20} h={14} /> : <span className="w-5" />}
                <span className="min-w-0 flex-1 truncate font-medium">{names.get(e.player_id)?.short ?? '—'}</span>
                <span className="hidden text-xs text-muted-foreground sm:inline">
                  {CATEGORY_LABEL[e.category]} · {e.rank}º{e.rank_within_team ? ` · ${e.rank_within_team}º do time` : ''}
                </span>
                <span className="w-10 text-right font-mono">{fmtDec(e.score, 1)}</span>
              </li>
            ))}
          </ol>
        </div>
      )}
      {rows.length > 0 && (
        <div className="min-w-0">
          <SectionHeading title="Estatísticas dos jogadores" />
          <Tabs value={String(teamId)} onValueChange={(v) => setTeamId(Number(v))} className="mt-2">
            <TabsList variant="line" className="gap-4 p-0 group-data-[orientation=horizontal]/tabs:h-auto">
              {teams.map((t) => (
                <TabsTrigger
                  key={t.id}
                  value={String(t.id)}
                  className="h-auto min-h-11 flex-none gap-1.5 rounded-none px-1 py-2 group-data-[orientation=horizontal]/tabs:after:bottom-0 md:min-h-9"
                >
                  {t.code && <Flag code={t.code} w={20} h={14} />}
                  {t.code ?? t.id}
                </TabsTrigger>
              ))}
            </TabsList>
          </Tabs>
          <Table className="mt-2">
            <TableHeader>
              <TableRow className="text-left text-xs uppercase tracking-wide text-muted-foreground hover:bg-transparent">
                <TableHead className="h-auto py-2 pr-3 pl-0 font-semibold text-muted-foreground">Jogador</TableHead>
                {COLUMNS.map((c, i) => visible[i] && <TableHead key={c.label} className="h-auto whitespace-nowrap px-2 py-2 text-right font-semibold text-muted-foreground">{c.label}</TableHead>)}
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((r) => (
                <TableRow key={r.id}>
                  <TableCell className="py-2 pr-3 pl-0 font-medium">{names.get(r.id)?.short ?? '—'}</TableCell>
                  {r.cells.map((c, i) => visible[i] && <TableCell key={i} className="px-2 py-2 text-right font-mono">{c ?? '—'}</TableCell>)}
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <p className="mt-2.5 text-xs text-muted-foreground md:hidden">
            Deslize para o lado para ver finalizações, passes e defesas.
          </p>
        </div>
      )}
    </section>
  )
}
