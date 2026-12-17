import { useState, type ReactNode } from 'react'
import { ArrowLeft, ArrowRight, Footprints, Volleyball } from 'lucide-react'
import { Link, useParams } from 'react-router-dom'
import { editionTitle, useEdition } from '@/components/EditionHeader'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { MatchBroadcasts } from '@/components/MatchBroadcasts'
import { MatchHighlights } from '@/components/MatchHighlights'
import { MatchStatistics } from '@/components/MatchStatistics'
import { SectionHeading } from '@/components/SectionHeading'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useMatch, useMatchBroadcasts, useMatchDetails, useMatchStatistics, useOverview, useTeam, useTimeline } from '@/lib/api'
import { fmtInt, fmtTime, fmtWeekday, isUpcoming, minuteValue, periodOf, SHOOTOUT, stageName, teamName, winnerOf, seasonYear } from '@/lib/format'
import { pitchSpots, type PitchSide, type PitchSpot } from '@/lib/lineup'
import { usePlayerNames } from '@/lib/players'
import { teamStatRows } from '@/lib/teamStats'
import type { MatchDetails, MatchTimeline, TeamSheet } from '@/lib/types'

type Names = Map<number, { name: string; short: string; number: number | null; position: number }>
type Side = PitchSide
type Line = { icon: ReactNode; text: string; sub?: string; muted?: boolean }
type Ev = {
  side: Side
  minute: string
  period: number
  order: number
  kind: 'goal' | 'yellow' | 'red' | 'sub' | 'miss'
  lines: Line[]
}

const CARD_YELLOW = 1
const CARD_RED = 2
const CARD_DOUBLE_YELLOW = 3

const cardIcon = (kind: 'yellow' | 'red') => (
  <span className={`block h-3.5 w-2.5 shrink-0 rounded-[1px] ${kind === 'yellow' ? 'bg-accent' : 'bg-destructive'}`} />
)

const PERIOD_LABEL: Record<number, string> = { 3: '1º tempo', 5: '2º tempo', 7: 'Prorrogação', 9: 'Prorrogação' }

function buildEvents(d: MatchDetails, tl: MatchTimeline | undefined, names: Names): Ev[] {
  const nm = (id: number | null | undefined) => (id ? names.get(id)?.short ?? '—' : '—')
  const out: Ev[] = []
  ;([['home', d.home_team], ['away', d.away_team]] as [Side, TeamSheet][]).forEach(([side, sheet]) => {
    for (const g of sheet.goals) {
      if (g.period === SHOOTOUT) continue
      const assist = (tl?.assists ?? []).find((a) => a.scorer_id === g.player_id && a.minute === g.minute)
      const tag = g.type === 1 || g.type === 4 ? 'pênalti' : g.type === 3 ? 'contra' : ''
      const lines: Line[] = [{ icon: <Volleyball className="size-3.5" />, text: nm(g.player_id), sub: tag }]
      if (assist && !tag) {
        lines.push({ icon: <Footprints className="size-3.5" />, text: nm(assist.assist_player_id), muted: true })
      }
      out.push({ side, minute: g.minute, period: periodOf(g.period, g.minute), order: g.order, kind: 'goal', lines })
    }
    for (const b of sheet.bookings) {
      if (!b.player_id) continue
      const red = b.card === CARD_RED || b.card === CARD_DOUBLE_YELLOW
      out.push({
        side,
        minute: b.minute,
        period: periodOf(b.period, b.minute),
        order: b.order,
        kind: red ? 'red' : 'yellow',
        lines: [{ icon: cardIcon(red ? 'red' : 'yellow'), text: nm(b.player_id), sub: b.card === CARD_DOUBLE_YELLOW ? '2º amarelo' : '' }],
      })
    }
    for (const s of sheet.substitutions) {
      out.push({
        side,
        minute: s.minute,
        period: periodOf(s.period, s.minute),
        order: s.order,
        kind: 'sub',
        lines: [
          { icon: <ArrowRight className="size-3.5 text-success" />, text: nm(s.player_on_id) },
          { icon: <ArrowLeft className="size-3.5 text-destructive" />, text: nm(s.player_off_id), muted: true },
        ],
      })
    }
  })
  for (const p of tl?.penalties ?? []) {
    if (p.period === SHOOTOUT || p.outcome === 41) continue
    const side: Side = p.team_id === d.home_team.team_id ? 'home' : 'away'
    out.push({
      side,
      minute: p.minute,
      period: periodOf(p.period, p.minute),
      order: 1000 + p.order,
      kind: 'miss',
      lines: [{ icon: <span className="text-destructive">✕</span>, text: nm(p.player_id), sub: 'pênalti perdido' }],
    })
  }
  return out.sort((a, b) => a.period - b.period || minuteValue(a.minute) - minuteValue(b.minute) || a.order - b.order)
}

function LineView({ line, reverse }: { line: Line; reverse?: boolean }) {
  return (
    <span className={`flex items-center gap-1.5 ${reverse ? 'flex-row-reverse' : ''}`}>
      <span className="flex w-3.5 shrink-0 justify-center">{line.icon}</span>
      <span className={`min-w-0 ${line.muted ? 'text-muted-foreground' : ''}`}>
        <span className={line.muted ? '' : 'font-medium'}>{line.text}</span>
        {line.sub && <span className="text-muted-foreground"> · {line.sub}</span>}
      </span>
    </span>
  )
}

function EventCell({ ev }: { ev: Ev }) {
  const home = ev.side === 'home'
  return (
    <span className={`flex flex-col gap-0.5 py-1.5 text-sm ${home ? 'items-end text-right' : 'items-start'}`}>
      {ev.lines.map((l, i) => <LineView key={i} line={l} reverse={home} />)}
    </span>
  )
}

function Timeline({ d, tl, names, homeId, codes }: { d: MatchDetails; tl?: MatchTimeline; names: Names; homeId: number; codes: Record<Side, string | undefined> }) {
  const events = buildEvents(d, tl, names)
  const groups = new Map<number, Ev[]>()
  for (const e of events) groups.set(e.period === 9 ? 7 : e.period, [...(groups.get(e.period === 9 ? 7 : e.period) ?? []), e])
  const shootout = (tl?.penalties ?? []).filter((p) => p.period === SHOOTOUT).sort((a, b) => a.order - b.order)
  const nm = (id: number) => names.get(id)?.short ?? '—'

  return (
    <section>
      <div className="hidden md:block"><SectionHeading title="Linha do tempo" note="Gol · Assistência · ▮ Cartão · → Entra · ← Sai" /></div>
      {[...groups.entries()].sort((x, y) => x[0] - y[0]).map(([period, evs]) => {
        const upTo = events.slice(0, events.indexOf(evs[evs.length - 1]) + 1).filter((e) => e.kind === 'goal')
        const h = upTo.filter((e) => e.side === 'home').length
        const a = upTo.length - h
        return (
          <div key={period}>
            <div className="mt-4 flex items-center justify-between bg-muted px-3 py-2 text-xs font-semibold uppercase tracking-wide">
              <span>{PERIOD_LABEL[period] ?? 'Jogo'}</span>
              <span>{h} – {a}</span>
            </div>
            {evs.map((e, i) => (
              <div key={i}>
                <div className="hidden min-h-11 grid-cols-[1fr_72px_1fr] items-center border-b border-border md:grid">
                  {e.side === 'home' ? <EventCell ev={e} /> : <span />}
                  <span className="text-center font-mono text-xs text-muted-foreground">{e.minute}</span>
                  {e.side === 'away' ? <EventCell ev={e} /> : <span />}
                </div>
                <div className="grid min-h-12 grid-cols-[44px_20px_minmax(0,1fr)] items-center gap-x-2 border-b border-border py-1.5 text-sm md:hidden">
                  <span className="font-mono text-xs text-muted-foreground">{e.minute}</span>
                  {codes[e.side] ? <Flag code={codes[e.side]!} w={20} h={14} /> : <span />}
                  <span className="flex min-w-0 flex-col gap-0.5">
                    {e.lines.map((l, i) => <LineView key={i} line={l} />)}
                  </span>
                </div>
              </div>
            ))}
          </div>
        )
      })}
      {shootout.length > 0 && (
        <div className="mt-4">
          <div className="flex items-center justify-between bg-muted px-3 py-2 text-xs font-semibold uppercase tracking-wide">
            <span>Disputa de pênaltis</span>
            <span>{shootout[shootout.length - 1].shootout_score.home} – {shootout[shootout.length - 1].shootout_score.away}</span>
          </div>
          {[homeId, d.away_team.team_id].map((tid) => (
            <div key={tid} className="flex flex-wrap items-center gap-x-4 gap-y-1 border-b border-border py-3 text-sm">
              {shootout.filter((p) => p.team_id === tid).map((p) => (
                <span key={p.order} className="flex items-center gap-1.5">
                  <span className={`size-2.5 rounded-full ${p.outcome === 41 ? 'bg-success' : 'bg-destructive'}`} />
                  <span className={p.outcome === 41 ? '' : 'text-muted-foreground line-through'}>{nm(p.player_id)}</span>
                  {p.outcome !== 41 && <span className="text-destructive">✕</span>}
                </span>
              ))}
            </div>
          ))}
        </div>
      )}
    </section>
  )
}

function placeStarters(sheet: TeamSheet, side: Side, tactics?: string): PitchSpot[] {
  return pitchSpots(sheet.players.filter((p) => p.status === 1), side, tactics)
}

type Discipline = { yellows: number; red: boolean; sentOff: boolean }

// Cards per player. FIFA stores a second yellow as DoubleYellow, so it counts
// as the second yellow and sends the player off; a straight red adds the red.
function disciplineOf(sheet: TeamSheet): Map<number, Discipline> {
  const out = new Map<number, Discipline>()
  for (const b of sheet.bookings) {
    if (!b.player_id) continue
    const cur = out.get(b.player_id) ?? { yellows: 0, red: false, sentOff: false }
    if (b.card === CARD_YELLOW || b.card === CARD_DOUBLE_YELLOW) cur.yellows++
    if (b.card === CARD_RED) cur.red = true
    if (b.card === CARD_RED || b.card === CARD_DOUBLE_YELLOW) cur.sentOff = true
    out.set(b.player_id, cur)
  }
  return out
}

function Pitch({ d, names, homeTactics, awayTactics }: { d: MatchDetails; names: Names; homeTactics?: string; awayTactics?: string }) {
  const sides: [Side, TeamSheet, string | undefined][] = [['home', d.home_team, homeTactics], ['away', d.away_team, awayTactics]]
  const disciplines = { home: disciplineOf(d.home_team), away: disciplineOf(d.away_team) }
  return (
    <div>
      <div className="mb-2 flex justify-between text-xs font-semibold uppercase tracking-wide text-muted-foreground">
        <span>Mandante {homeTactics}</span>
        <span>Visitante {awayTactics}</span>
      </div>
      <div className="relative h-[640px] w-full overflow-hidden rounded-lg bg-muted">
        <div className="absolute inset-x-0 top-1/2 h-px bg-border" />
        <div className="absolute left-1/2 top-1/2 size-24 -translate-x-1/2 -translate-y-1/2 rounded-full border border-border" />
        {sides.flatMap(([side, sheet, tactics]) =>
          placeStarters(sheet, side, tactics).map(({ player: p, left, top }) => {
            const n = names.get(p.player_id)
            const dis = disciplines[side].get(p.player_id)
            return (
              <div
                key={`${side}-${p.player_id}`}
                className={`absolute flex w-[72px] -translate-x-1/2 -translate-y-1/2 flex-col items-center sm:w-20 ${dis?.sentOff ? 'opacity-50 grayscale' : ''}`}
                style={{ left: `${left}%`, top: `${top}%` }}
              >
                {(() => {
                  const badge = (
                    <span
                      className={`flex size-7 items-center justify-center rounded-full border text-xs font-bold ${
                        side === 'home' ? 'border-foreground bg-ink text-white' : 'border-foreground bg-white text-foreground'
                      } ${p.captain ? 'ring-2 ring-accent ring-offset-1' : ''}`}
                      tabIndex={p.captain ? 0 : undefined}
                      aria-label={p.captain ? 'Capitão' : undefined}
                    >
                      {p.shirt_number || n?.number || ''}
                    </span>
                  )
                  return p.captain ? (
                    <Tooltip>
                      <TooltipTrigger asChild>{badge}</TooltipTrigger>
                      <TooltipContent>Capitão</TooltipContent>
                    </Tooltip>
                  ) : badge
                })()}
                <span className="mt-0.5 flex max-w-full items-center gap-0.5 text-[11px] font-medium leading-tight">
                  <span className={`truncate ${dis?.sentOff ? 'line-through' : ''}`}>{n?.short ?? ''}</span>
                  {dis && (
                    <span className="flex shrink-0 gap-px">
                      {Array.from({ length: dis.yellows }, (_, i) => <span key={i}>{cardIcon('yellow')}</span>)}
                      {dis.red && cardIcon('red')}
                    </span>
                  )}
                </span>
              </div>
            )
          }),
        )}
      </div>
    </div>
  )
}

export default function MatchPage() {
  const matchId = Number(useParams().matchId)
  const match = useMatch(matchId)
  const m = match.data
  const seasonId = m?.season_id ?? 0
  const scheduled = match.data ? isUpcoming(match.data) : false
  const details = useMatchDetails(matchId, !scheduled)
  const timeline = useTimeline(matchId, !scheduled)
  const statistics = useMatchStatistics(matchId, !scheduled)
  const broadcasts = useMatchBroadcasts(matchId)
  const overview = useOverview(seasonId)
  const { season } = useEdition(seasonId)
  const home = useTeam(m?.home_team.team_id ?? 0)
  const away = useTeam(m?.away_team.team_id ?? 0)
  const { names } = usePlayerNames(seasonId, m ? [m.home_team.team_id, m.away_team.team_id] : [])
  const stage = overview.data?.stages.find((s) => s.stage_id === m?.stage_id)
  const [tab, setTab] = useState<'timeline' | 'stats' | 'lineups' | 'highlights'>('timeline')

  const teamRows = statistics.data && m ? teamStatRows(statistics.data, m.home_team.team_id, m.away_team.team_id, [m.home_possession, m.away_possession]) : undefined
  const hasTeamStats = !!teamRows && teamRows.general.length > 0

  const hasHighlights = !!statistics.data && (statistics.data.power_ranking.entries.length > 0 || statistics.data.players.length > 0)
  const highlights = hasHighlights && (
    <MatchHighlights
      statistics={statistics.data!}
      names={names}
      teams={[
        { id: m?.home_team.team_id ?? 0, code: home.data?.country_code },
        { id: m?.away_team.team_id ?? 0, code: away.data?.country_code },
      ]}
    />
  )

  if (!m) return <main className="page-x py-16 text-muted-foreground">Carregando…</main>

  const pen = m.penalty_shootout_score
  const w = winnerOf(m)
  const upcoming = isUpcoming(m)
  const status = upcoming ? 'Agendado' : m.result_type === 2 ? 'Encerrado · Pênaltis' : m.result_type === 3 ? 'Encerrado · Prorrogação' : 'Encerrado'
  const sideBlock = (side: Side) => {
    const t = side === 'home' ? home.data : away.data
    const goals = (side === 'home' ? details.data?.home_team : details.data?.away_team)?.goals ?? []
    const lines = new Map<number, string[]>()
    for (const g of goals.filter((g) => g.period !== SHOOTOUT)) {
      const tag = g.type === 1 || g.type === 4 ? ' (pên.)' : g.type === 3 ? ' (contra)' : ''
      lines.set(g.player_id, [...(lines.get(g.player_id) ?? []), `${g.minute}${tag}`])
    }
    return (
      <div className={`flex min-w-0 flex-1 flex-col items-center gap-2 text-center md:text-left ${side === 'home' ? 'md:items-start' : 'md:items-end md:text-right'}`}>
        <div className={`flex max-w-full flex-col items-center gap-2 md:flex-row md:gap-3 ${side === 'away' ? 'md:flex-row-reverse' : ''}`}>
          {t && <Flag code={t.country_code} w={48} h={32} />}
          <span className="font-display-title max-w-full break-words text-xl leading-none md:text-5xl">
            {m[`${side}_team`].team_id > 0 ? teamName(t) : (side === 'home' ? m.place_holder_home : m.place_holder_away) || 'A definir'}
          </span>
        </div>
        <p className="hidden text-sm text-nav-muted md:block">
          {[...lines.entries()].map(([id, mins]) => `${names.get(id)?.short ?? '—'} ${mins.join(', ')}`).join(' · ')}
        </p>
      </div>
    )
  }

  const tabTrigger =
    'h-auto min-h-12 flex-none shrink-0 rounded-none border-0 px-0! py-0! text-sm text-nav-muted hover:text-white data-[state=active]:text-white after:bg-accent group-data-[orientation=horizontal]/tabs:after:bottom-0 group-data-[orientation=horizontal]/tabs:after:h-[3px]'

  return (
    <main className="pb-16">
      <section className="bg-ink text-white">
        <div className="page-x pb-4 md:pb-5">
          <div className="flex items-center justify-between gap-3 pt-4 md:pt-2">
            <Link
              to={`/seasons/${seasonId}`}
              className="-my-2 inline-flex min-w-0 items-center gap-1 py-2 text-[13px] text-nav-muted hover:text-white md:hidden"
            >
              <span aria-hidden="true">←</span>
              <span className="truncate">
                {season ? editionTitle(season) : '…'}
                {stage ? ` · ${stageName(stage)}` : ''}
              </span>
            </Link>
            <div className="hidden min-w-0 md:block">
              <Crumbs
                dark
                items={[
                  { label: season ? editionTitle(season) : '…', to: `/seasons/${seasonId}` },
                  { label: stage ? stageName(stage) : '…', to: `/seasons/${seasonId}/knockout` },
                  { label: upcoming ? `Jogo nº ${m.match_number}` : home.data && away.data ? `${teamName(home.data)} × ${teamName(away.data)}` : '…' },
                ]}
              />
            </div>
            <span className="shrink-0 whitespace-nowrap rounded-full border border-nav-border px-2.5 py-1 text-[11px] font-semibold uppercase tracking-wide md:px-3 md:text-xs">
              {status}
            </span>
          </div>
          <div className="mt-6 flex items-center md:mt-8">
            {sideBlock('home')}
            <div className="shrink-0 px-2 text-center md:px-10">
              <div className="font-display-title whitespace-nowrap text-[64px] leading-[56px] md:text-[146px] md:leading-[120px]">
                {upcoming ? (
                  <span className="text-muted-foreground">{fmtTime(m.local_date)}</span>
                ) : (
                  <>
                    <span className={w === m.home_team.team_id ? 'text-accent' : ''}>{m.regular_score.home}</span> – <span className={w === m.away_team.team_id ? 'text-accent' : ''}>{m.regular_score.away}</span>
                  </>
                )}
              </div>
              {pen && <p className="mt-2 text-sm text-nav-muted">Pênaltis {pen.home} – {pen.away}</p>}
            </div>
            {sideBlock('away')}
          </div>
          <div className="mt-6 flex flex-col items-start gap-3 pt-4 text-sm text-nav-muted md:mt-8 md:flex-row md:items-center md:justify-between md:gap-6 md:border-t md:border-nav-border">
            <div className="flex min-w-0 flex-wrap gap-x-4 gap-y-1 text-xs md:gap-x-8 md:text-sm">
              <span>{fmtWeekday(m.local_date)} {season && seasonYear(season.start_date)} · {fmtTime(m.local_date)} local</span>
              {m.stadium.name && <span>{m.stadium.name}</span>}
              {m.attendance > 0 && <span>Público {fmtInt(m.attendance)}</span>}
              <span>Jogo nº {m.match_number}</span>
            </div>
            {m.home_team.team_id > 0 && m.away_team.team_id > 0 && (
              <Link
                to={`/teams/${m.home_team.team_id}/head-to-head/${m.away_team.team_id}`}
                className="inline-flex shrink-0 items-center gap-1.5 font-medium text-accent hover:underline"
              >
                Confronto direto →
              </Link>
            )}
          </div>
        </div>
        <div className="border-y border-nav-border">
          <Tabs value={tab} onValueChange={(v) => setTab(v as typeof tab)} className="min-w-0">
            <TabsList
              variant="line"
              className="mx-auto flex w-full max-w-[1440px] scroll-px-4 flex-nowrap justify-start gap-5 overflow-x-auto px-4 py-0 whitespace-nowrap text-nav-muted [scrollbar-width:none] [&::-webkit-scrollbar]:hidden group-data-[orientation=horizontal]/tabs:h-auto md:gap-8 md:px-20"
            >
              <TabsTrigger value="timeline" className={tabTrigger}>Linha do tempo</TabsTrigger>
              {hasTeamStats && <TabsTrigger value="stats" className={tabTrigger}>Estatísticas</TabsTrigger>}
              <TabsTrigger value="lineups" className={`${tabTrigger} md:hidden`}>Escalações</TabsTrigger>
              {hasHighlights && <TabsTrigger value="highlights" className={tabTrigger}>Destaques</TabsTrigger>}
            </TabsList>
          </Tabs>
        </div>
      </section>

      {!!broadcasts.data?.length && (
        <div className="page-x mt-6 md:mt-10">
          <MatchBroadcasts broadcasts={broadcasts.data} />
        </div>
      )}

      <div className="page-x mt-6 flex flex-col gap-12 md:mt-10 md:flex-row">
        <div className={`min-w-0 md:w-[776px] ${tab === 'timeline' ? '' : 'hidden'} ${tab === 'highlights' || tab === 'stats' ? '' : 'md:block'}`}>
          {details.data ? <Timeline d={details.data} tl={timeline.data} names={names} homeId={m.home_team.team_id} codes={{ home: home.data?.country_code, away: away.data?.country_code }} /> : null}
        </div>
        {hasTeamStats && (
          <div className={`min-w-0 md:w-[776px] ${tab === 'stats' ? '' : 'hidden'}`}>
            <MatchStatistics rows={teamRows} homeName={teamName(home.data)} awayName={teamName(away.data)} />
          </div>
        )}
        <section className={`min-w-0 md:w-[440px] ${tab === 'lineups' ? '' : 'hidden'} ${tab === 'highlights' ? '' : 'md:block'}`}>
          <div className="hidden md:block"><SectionHeading title="Escalações" /></div>
          <div className="mt-4">
            {details.data && <Pitch d={details.data} names={names} homeTactics={m.home_team.tactics} awayTactics={m.away_team.tactics} />}
          </div>
        </section>
        {highlights && <div className={`min-w-0 md:w-full ${tab === 'highlights' ? '' : 'hidden'}`}>{highlights}</div>}
      </div>
    </main>
  )
}
