import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useMatches, useProbabilities } from '@/lib/api'
import { dayKey, fmtTime, fmtWeekday, groupName, isUpcoming, sideLabel, stageName, stageShort, teamName, winnerOf } from '@/lib/format'
import type { MatchEntry, MatchProbability } from '@/lib/types'

const ALL = 'all'

function FilterSelect({ label, value, onChange, options }: { label: string; value: string; onChange: (v: string) => void; options: [string, string][] }) {
  return (
    <Select value={value} onValueChange={onChange}>
      <SelectTrigger className="w-full min-w-0 data-[size=default]:h-11 md:data-[size=default]:h-9 lg:w-[200px]">
        <span className="flex min-w-0 items-center gap-2">
          <span className="shrink-0 text-muted-foreground">{label}</span>
          <span className="truncate"><SelectValue /></span>
        </span>
      </SelectTrigger>
      <SelectContent>
        <SelectItem value={ALL}>Todos</SelectItem>
        {options.map(([v, l]) => (
          <SelectItem key={v} value={v}>{l}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}

const pct = (v: number) => Math.round(v * 100)

// Chances of home win, draw and away win for a fixture, as a three-part bar.
// Compact (numbers only) in the desktop row, labelled in the mobile card.
function ProbabilityBar({ p, m }: { p: MatchProbability; m?: MatchEntry }) {
  const label = `Casa ${pct(p.home)}%, empate ${pct(p.draw)}%, fora ${pct(p.away)}%`
  const labelled = m !== undefined
  const bar = (
    <span className={`block ${labelled ? 'w-full' : 'mx-auto mt-1 w-24'}`} role="img" aria-label={label} tabIndex={labelled ? undefined : 0}>
      <span className="flex h-1.5 overflow-hidden rounded-full">
        <span className="bg-foreground" style={{ width: `${p.home * 100}%` }} />
        <span className="bg-muted-foreground/40" style={{ width: `${p.draw * 100}%` }} />
        <span className="bg-foreground/50" style={{ width: `${p.away * 100}%` }} />
      </span>
      <span className={`flex justify-between text-muted-foreground ${labelled ? 'mt-1 gap-2 text-xs' : 'mt-0.5 text-[10px] leading-none'}`}>
        <span className={labelled ? 'min-w-0' : undefined}>{labelled ? `${teamName(m.home)} ${pct(p.home)}%` : pct(p.home)}</span>
        <span className={labelled ? 'shrink-0' : undefined}>{labelled ? `Empate ${pct(p.draw)}%` : pct(p.draw)}</span>
        <span className={labelled ? 'min-w-0 text-right' : undefined}>{labelled ? `${teamName(m.away)} ${pct(p.away)}%` : pct(p.away)}</span>
      </span>
    </span>
  )
  // The labelled card already prints every number; only the compact row needs the explanation.
  if (labelled) return bar
  return (
    <Tooltip>
      <TooltipTrigger asChild>{bar}</TooltipTrigger>
      <TooltipContent>{label}</TooltipContent>
    </Tooltip>
  )
}

// Stacked card used below the md breakpoint, where the desktop grid does not fit.
function MatchCard({ m, probability }: { m: MatchEntry; probability?: MatchProbability }) {
  const w = winnerOf(m)
  const upcoming = isUpcoming(m)
  const pen = m.penalty_shootout_score
  const cls = (id: number) => (w === null || w === id ? 'font-semibold' : 'text-muted-foreground')
  return (
    <span className="flex flex-col gap-3 py-4 text-sm">
      <span className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
        <span className="min-w-0">{fmtWeekday(m.local_date)} · {fmtTime(m.local_date)}</span>
        <Badge variant="secondary">{m.group ? groupName(m.group.name) : stageShort(m.stage)}</Badge>
      </span>
      <span className="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-3 text-base">
        <span className={`flex min-w-0 items-center gap-2 ${cls(m.home_team.team_id)}`}>
          <Flag code={m.home.country_code} /> <span className="min-w-0 break-words">{sideLabel(m, 'home')}</span>
        </span>
        <span className="shrink-0 whitespace-nowrap text-center">
          {upcoming ? (
            <span className="text-sm text-muted-foreground">Agendado</span>
          ) : (
            <span className="font-display text-2xl font-extrabold">{m.regular_score.home} – {m.regular_score.away}</span>
          )}
          {pen && <span className="block text-xs leading-none text-muted-foreground">pên. {pen.home}–{pen.away}</span>}
        </span>
        <span className={`flex min-w-0 items-center justify-end gap-2 text-right ${cls(m.away_team.team_id)}`}>
          <span className="min-w-0 break-words">{sideLabel(m, 'away')}</span> <Flag code={m.away.country_code} />
        </span>
      </span>
      {upcoming && probability && <ProbabilityBar p={probability} m={m} />}
    </span>
  )
}

export function MatchRow({ m, probability }: { m: MatchEntry; probability?: MatchProbability }) {
  const w = winnerOf(m)
  const upcoming = isUpcoming(m)
  const pen = m.penalty_shootout_score
  const cls = (id: number) => (w === null || w === id ? 'font-semibold' : 'text-muted-foreground')
  return (
    <Link to={`/matches/${m.match_id}`} className="block border-b border-border hover:bg-muted/50">
      <span className="md:hidden"><MatchCard m={m} probability={probability} /></span>
      <span className="hidden h-14 grid-cols-[56px_252px_112px_252px_132px_1fr_24px] items-center gap-0 text-sm md:grid">
        <span className="text-muted-foreground">{fmtTime(m.local_date)}</span>
        <span className={`flex items-center justify-end gap-2 ${cls(m.home_team.team_id)}`}>
          {sideLabel(m, 'home')} <Flag code={m.home.country_code} />
        </span>
        <span className="text-center">
          {upcoming ? (
            <>
              <span className="text-sm text-muted-foreground">Agendado</span>
              {probability && <ProbabilityBar p={probability} />}
            </>
          ) : (
            <span className="font-display text-2xl font-extrabold">{m.regular_score.home} – {m.regular_score.away}</span>
          )}
          {pen && <span className="block text-xs leading-none text-muted-foreground">pên. {pen.home}–{pen.away}</span>}
        </span>
        <span className={`flex items-center gap-2 ${cls(m.away_team.team_id)}`}>
          <Flag code={m.away.country_code} /> {sideLabel(m, 'away')}
        </span>
        <span className="pl-4"><Badge variant="secondary">{m.group ? groupName(m.group.name) : stageShort(m.stage)}</Badge></span>
        <span className="truncate text-muted-foreground">{m.stadium.name}</span>
        <span className="text-right text-muted-foreground">→</span>
      </span>
    </Link>
  )
}

export default function SeasonMatches() {
  const seasonId = Number(useParams().seasonId)
  const matches = useMatches(seasonId)
  const probabilities = useProbabilities(seasonId, (matches.data ?? []).some(isUpcoming))
  const chances = new Map((probabilities.data ?? []).map((p) => [p.match_id, p]))
  const [stage, setStage] = useState(ALL)
  const [group, setGroup] = useState(ALL)
  const [team, setTeam] = useState(ALL)
  const [mode, setMode] = useState<'date' | 'stage'>('date')

  const all = matches.data ?? []
  const stages = new Map(all.map((m) => [String(m.stage_id), m.stage]))
  const groups = new Map(all.filter((m) => m.group).map((m) => [String(m.group!.group_id), m.group!]))
  const teams = new Map(all.flatMap((m) => [m.home, m.away]).filter((t) => t.team_id > 0).map((t) => [String(t.team_id), t]))
  // A season still to start lists its fixtures from the first kickoff on.
  const ascending = all.length > 0 && all.every(isUpcoming)

  const filtered = all
    .filter((m) => stage === ALL || String(m.stage_id) === stage)
    .filter((m) => group === ALL || String(m.group_id) === group)
    .filter((m) => team === ALL || [m.home_team.team_id, m.away_team.team_id].map(String).includes(team))
    .sort((a, b) => (ascending ? a.date.localeCompare(b.date) : b.date.localeCompare(a.date)))

  const sections = new Map<string, { title: string; note: string; items: MatchEntry[]; order: number }>()
  for (const m of filtered) {
    const key = mode === 'date' ? dayKey(m.local_date) : String(m.stage_id)
    const sec = sections.get(key) ?? {
      title: mode === 'date' ? fmtWeekday(m.local_date).replace(/^./, (c) => c.toUpperCase()) : stageName(m.stage),
      note: '',
      items: [],
      order: m.stage.order,
    }
    sec.items.push(m)
    sec.note = `${sec.items.length} ${sec.items.length === 1 ? 'jogo' : 'jogos'}${mode === 'date' ? ' · horário local' : ''}`
    sections.set(key, sec)
  }
  const ordered = [...sections.values()].sort((a, b) => (mode === 'stage' ? b.order - a.order : 0))

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-6 flex flex-col gap-3 md:mt-8 lg:flex-row lg:items-center lg:justify-between">
        <div className="grid grid-cols-1 gap-2 sm:grid-cols-3 lg:flex lg:gap-3">
          <FilterSelect label="Fase" value={stage} onChange={setStage} options={[...stages].sort((a, b) => a[1].order - b[1].order).map(([v, s]) => [v, stageName(s)])} />
          <FilterSelect label="Grupo" value={group} onChange={setGroup} options={[...groups].sort((a, b) => a[1].order - b[1].order).map(([v, g]) => [v, groupName(g.name)])} />
          <FilterSelect label="Time" value={team} onChange={setTeam} options={[...teams].map(([v, t]) => [v, teamName(t)] as [string, string]).sort((a, b) => a[1].localeCompare(b[1], 'pt-BR'))} />
        </div>
        <Tabs value={mode} onValueChange={(v) => setMode(v as 'date' | 'stage')} className="w-full lg:w-auto">
          <TabsList className="grid w-full grid-cols-2 group-data-[orientation=horizontal]/tabs:h-11 md:group-data-[orientation=horizontal]/tabs:h-9 lg:inline-flex lg:w-fit">
            <TabsTrigger value="date">Por data</TabsTrigger>
            <TabsTrigger value="stage">Por fase</TabsTrigger>
          </TabsList>
        </Tabs>
      </div>
      <div className="page-x mt-6 space-y-10">
        {ordered.map((sec) => (
          <section key={sec.title}>
            <div className="flex items-baseline justify-between gap-3 border-b-2 border-foreground pb-2">
              <h2 className="font-display-title min-w-0 text-2xl leading-none">{sec.title}</h2>
              <span className="shrink-0 text-right text-sm text-muted-foreground">{sec.note}</span>
            </div>
            {sec.items.map((m) => <MatchRow key={m.match_id} m={m} probability={chances.get(m.match_id)} />)}
          </section>
        ))}
      </div>
    </main>
  )
}
