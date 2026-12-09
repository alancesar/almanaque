import { Link, useParams } from 'react-router-dom'
import { editionTitle, useEdition } from '@/components/EditionHeader'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { useMatch, useMatchDetails, useOverview, useTeam, useTimeline } from '@/lib/api'
import { fmtInt, fmtTime, fmtWeekday, minuteValue, periodOf, SHOOTOUT, stageName, teamName, winnerOf, seasonYear } from '@/lib/format'
import { usePlayerNames } from '@/lib/players'
import type { MatchDetails, MatchTimeline, PlayerDetails, TeamSheet } from '@/lib/types'

type Names = Map<number, { name: string; short: string; number: number | null; position: number }>
type Side = 'home' | 'away'
type Ev = {
  side: Side
  minute: string
  period: number
  order: number
  kind: 'goal' | 'yellow' | 'red' | 'sub' | 'miss'
  text: string
  sub?: string
}

const PERIOD_LABEL: Record<number, string> = { 3: '1º tempo', 5: '2º tempo', 7: 'Prorrogação', 9: 'Prorrogação' }

function buildEvents(d: MatchDetails, tl: MatchTimeline | undefined, names: Names): Ev[] {
  const nm = (id: number | null | undefined) => (id ? names.get(id)?.short ?? '—' : '—')
  const out: Ev[] = []
  ;([['home', d.home_team], ['away', d.away_team]] as [Side, TeamSheet][]).forEach(([side, sheet]) => {
    for (const g of sheet.goals) {
      if (g.period === SHOOTOUT) continue
      const assist = (tl?.assists ?? []).find((a) => a.scorer_id === g.player_id && a.minute === g.minute)
      const tag = g.type === 1 || g.type === 4 ? 'pênalti' : g.type === 3 ? 'contra' : assist ? `assist. ${nm(assist.assist_player_id)}` : ''
      out.push({ side, minute: g.minute, period: periodOf(g.period, g.minute), order: g.order, kind: 'goal', text: nm(g.player_id), sub: tag })
    }
    for (const b of sheet.bookings) {
      if (!b.player_id) continue
      out.push({ side, minute: b.minute, period: periodOf(b.period, b.minute), order: b.order, kind: b.card === 1 ? 'yellow' : 'red', text: nm(b.player_id) })
    }
    for (const s of sheet.substitutions) {
      out.push({ side, minute: s.minute, period: periodOf(s.period, s.minute), order: s.order, kind: 'sub', text: `entra ${nm(s.player_on_id)}`, sub: `sai ${nm(s.player_off_id)}` })
    }
  })
  for (const p of tl?.penalties ?? []) {
    if (p.period === SHOOTOUT || p.outcome === 41) continue
    const side: Side = p.team_id === d.home_team.team_id ? 'home' : 'away'
    out.push({ side, minute: p.minute, period: periodOf(p.period, p.minute), order: 1000 + p.order, kind: 'miss', text: nm(p.player_id), sub: 'pênalti perdido' })
  }
  return out.sort((a, b) => a.period - b.period || minuteValue(a.minute) - minuteValue(b.minute) || a.order - b.order)
}

function EventCell({ ev }: { ev: Ev }) {
  const icon = {
    goal: <span className="size-2.5 rounded-full bg-foreground" />,
    yellow: <span className="h-3.5 w-2.5 rounded-[1px] bg-accent" />,
    red: <span className="h-3.5 w-2.5 rounded-[1px] bg-destructive" />,
    sub: <span className="text-success">⇅</span>,
    miss: <span className="text-destructive">✕</span>,
  }[ev.kind]
  return (
    <span className={`flex items-center gap-2 text-sm ${ev.side === 'home' ? 'justify-end text-right' : ''}`}>
      {ev.side === 'away' && icon}
      <span><span className="font-medium">{ev.text}</span>{ev.sub && <span className="text-muted-foreground"> · {ev.sub}</span>}</span>
      {ev.side === 'home' && icon}
    </span>
  )
}

function Timeline({ d, tl, names, homeId }: { d: MatchDetails; tl?: MatchTimeline; names: Names; homeId: number }) {
  const events = buildEvents(d, tl, names)
  const groups = new Map<number, Ev[]>()
  for (const e of events) groups.set(e.period === 9 ? 7 : e.period, [...(groups.get(e.period === 9 ? 7 : e.period) ?? []), e])
  const shootout = (tl?.penalties ?? []).filter((p) => p.period === SHOOTOUT).sort((a, b) => a.order - b.order)
  const nm = (id: number) => names.get(id)?.short ?? '—'

  return (
    <section>
      <SectionHeading title="Linha do tempo" note="● Gol  ▮ Cartão  ⇅ Substituição" />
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
              <div key={i} className="grid h-11 grid-cols-[1fr_72px_1fr] items-center border-b border-border">
                {e.side === 'home' ? <EventCell ev={e} /> : <span />}
                <span className="text-center font-mono text-xs text-muted-foreground">{e.minute}</span>
                {e.side === 'away' ? <EventCell ev={e} /> : <span />}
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

type Spot = { p: PlayerDetails; left: number; top: number }

// FIFA's grid is x 2–18, y 1–12 (goalkeeper at y = 1). 2026 matches carry no
// coordinates, so fall back to one row per line (GK, DEF, MID, FWD).
function placeStarters(sheet: TeamSheet, side: Side): Spot[] {
  const starters = sheet.players.filter((p) => p.status === 1)
  const hasGrid = starters.some((p) => p.lineup_x > 0 && p.lineup_y > 0)
  const rowOf = (pos: number) => (pos === 0 ? 0 : pos === 1 ? 1 : pos === 2 ? 2 : 3)
  const lines = [0, 1, 2, 3].map((r) => starters.filter((p) => rowOf(p.position) === r))
  return starters.map((p) => {
    let x: number
    let y: number
    if (hasGrid && p.lineup_x > 0) {
      x = (p.lineup_x - 2) / 16
      y = (p.lineup_y - 1) / 11
    } else {
      const r = rowOf(p.position)
      const line = lines[r]
      x = (line.indexOf(p) + 1) / (line.length + 1)
      y = r / 3
    }
    const depth = 5 + y * 40
    return { p, left: 8 + x * 84, top: side === 'home' ? 98 - depth : depth }
  })
}

function Pitch({ d, names, homeTactics, awayTactics }: { d: MatchDetails; names: Names; homeTactics?: string; awayTactics?: string }) {
  const sides: [Side, TeamSheet][] = [['home', d.home_team], ['away', d.away_team]]
  return (
    <div>
      <div className="mb-2 flex justify-between text-xs font-semibold uppercase tracking-wide text-muted-foreground">
        <span>Mandante {homeTactics}</span>
        <span>Visitante {awayTactics}</span>
      </div>
      <div className="relative h-[640px] w-full overflow-hidden rounded-lg bg-muted">
        <div className="absolute inset-x-0 top-1/2 h-px bg-border" />
        <div className="absolute left-1/2 top-1/2 size-24 -translate-x-1/2 -translate-y-1/2 rounded-full border border-border" />
        {sides.flatMap(([side, sheet]) =>
          placeStarters(sheet, side).map(({ p, left, top }) => {
            const n = names.get(p.player_id)
            return (
              <div key={`${side}-${p.player_id}`} className="absolute flex w-16 -translate-x-1/2 -translate-y-1/2 flex-col items-center" style={{ left: `${left}%`, top: `${top}%` }}>
                <span
                  className={`flex size-7 items-center justify-center rounded-full border text-xs font-bold ${
                    p.captain ? 'border-foreground bg-accent text-accent-foreground' : side === 'home' ? 'border-foreground bg-foreground text-white' : 'border-foreground bg-white text-foreground'
                  }`}
                >
                  {p.shirt_number || n?.number || ''}
                </span>
                <span className="mt-0.5 max-w-full truncate text-[11px] font-medium">{n?.short ?? ''}</span>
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
  const details = useMatchDetails(matchId)
  const timeline = useTimeline(matchId)
  const overview = useOverview(seasonId)
  const { season } = useEdition(seasonId)
  const home = useTeam(m?.home_team.team_id ?? 0)
  const away = useTeam(m?.away_team.team_id ?? 0)
  const { names } = usePlayerNames(seasonId, m ? [m.home_team.team_id, m.away_team.team_id] : [])
  const stage = overview.data?.stages.find((s) => s.stage_id === m?.stage_id)

  if (!m) return <main className="page-x py-16 text-muted-foreground">Carregando…</main>

  const pen = m.penalty_shootout_score
  const w = winnerOf(m)
  const status = m.result_type === 2 ? 'Encerrado · Pênaltis' : m.result_type === 3 ? 'Encerrado · Prorrogação' : 'Encerrado'
  const sideBlock = (side: Side) => {
    const t = side === 'home' ? home.data : away.data
    const goals = (side === 'home' ? details.data?.home_team : details.data?.away_team)?.goals ?? []
    const lines = new Map<number, string[]>()
    for (const g of goals.filter((g) => g.period !== SHOOTOUT)) {
      const tag = g.type === 1 || g.type === 4 ? ' (pên.)' : g.type === 3 ? ' (contra)' : ''
      lines.set(g.player_id, [...(lines.get(g.player_id) ?? []), `${g.minute}${tag}`])
    }
    return (
      <div className={`flex flex-1 flex-col gap-2 ${side === 'home' ? 'items-start' : 'items-end text-right'}`}>
        <div className="flex items-center gap-3">
          {side === 'home' && t && <Flag code={t.country_code} w={48} h={32} />}
          <span className="font-display-title text-5xl leading-none">{teamName(t)}</span>
          {side === 'away' && t && <Flag code={t.country_code} w={48} h={32} />}
        </div>
        <p className="text-sm text-nav-muted">
          {[...lines.entries()].map(([id, mins]) => `${names.get(id)?.short ?? '—'} ${mins.join(', ')}`).join(' · ')}
        </p>
      </div>
    )
  }

  return (
    <main className="pb-16">
      <section className="bg-foreground text-white">
        <div className="page-x pb-8">
          <div className="flex items-center justify-between pt-2">
            <Crumbs
              dark
              items={[
                { label: season ? editionTitle(season) : '…', to: `/seasons/${seasonId}` },
                { label: stage ? stageName(stage) : '…', to: `/seasons/${seasonId}/knockout` },
                { label: home.data && away.data ? `${teamName(home.data)} × ${teamName(away.data)}` : '…' },
              ]}
            />
            <span className="rounded-full border border-nav-border px-3 py-1 text-xs font-semibold uppercase tracking-wide">{status}</span>
          </div>
          <div className="mt-8 flex items-center">
            {sideBlock('home')}
            <div className="px-10 text-center">
              <div className="font-display-title text-[146px] leading-[120px]">
                <span className={w === m.home_team.team_id ? 'text-accent' : ''}>{m.regular_score.home}</span> – <span className={w === m.away_team.team_id ? 'text-accent' : ''}>{m.regular_score.away}</span>
              </div>
              {pen && <p className="mt-2 text-sm text-nav-muted">Pênaltis {pen.home} – {pen.away}</p>}
            </div>
            {sideBlock('away')}
          </div>
          <div className="mt-8 flex items-center justify-between gap-6 border-t border-nav-border pt-4 text-sm text-nav-muted">
            <div className="flex flex-wrap gap-8">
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
      </section>

      <div className="page-x mt-10 flex gap-12">
        <div className="w-[776px]">
          {details.data ? <Timeline d={details.data} tl={timeline.data} names={names} homeId={m.home_team.team_id} /> : null}
        </div>
        <section className="w-[440px]">
          <SectionHeading title="Escalações" />
          <div className="mt-4">
            {details.data && <Pitch d={details.data} names={names} homeTactics={m.home_team.tactics} awayTactics={m.away_team.tactics} />}
          </div>
        </section>
      </div>
    </main>
  )
}
