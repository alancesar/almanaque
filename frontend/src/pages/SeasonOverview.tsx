import { Link, useParams } from 'react-router-dom'
import { ChampionPath } from '@/components/ChampionPath'
import { EditionHeader, useEdition } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { useMatchDetails, useMatches, useOverview, useTopScorers } from '@/lib/api'
import { fmtDayMonth, fmtDayMonthYear, fmtDec, fmtInt, SHOOTOUT, stageName, teamName, winnerOf } from '@/lib/format'
import { usePlayerNames } from '@/lib/players'
import type { GoalDetails, MatchEntry } from '@/lib/types'

// Goals on a team sheet already belong to the credited team (own goals included).
function scorerLine(goals: GoalDetails[], names: Map<number, { short: string }>) {
  const byPlayer = new Map<number, string[]>()
  for (const g of goals.filter((g) => g.period !== SHOOTOUT)) {
    const suffix = g.type === 1 || g.type === 4 ? ' (pên.)' : g.type === 3 ? ' (contra)' : ''
    byPlayer.set(g.player_id, [...(byPlayer.get(g.player_id) ?? []), `${g.minute}${suffix}`])
  }
  return [...byPlayer.entries()].map(([id, mins]) => `${names.get(id)?.short ?? '—'} ${mins.join(', ')}`).join(' · ')
}

function FinalCard({ final, seasonId, championId }: { final: MatchEntry; seasonId: number; championId?: number }) {
  const details = useMatchDetails(final.match_id)
  const { names } = usePlayerNames(seasonId, [final.home_team.team_id, final.away_team.team_id])
  const pen = final.penalty_shootout_score
  const winner = winnerOf(final)
  const champ = championId ?? winner
  const side = (t: MatchEntry['home'], goals: GoalDetails[]) => (
    <div className="flex flex-1 flex-col items-center gap-3">
      <Flag code={t.country_code} w={64} h={44} />
      <Link to={`/seasons/${seasonId}/teams/${t.team_id}`} className="font-display-title text-[28px] leading-none hover:underline">{teamName(t)}</Link>
      <span className={`text-xs font-semibold tracking-wide ${t.team_id === champ ? 'rounded-full bg-accent px-2 py-0.5 text-accent-foreground' : 'text-nav-muted'}`}>
        {t.team_id === champ ? 'CAMPEÃ' : 'VICE'}
      </span>
      <p className="min-h-10 text-center text-sm text-nav-muted">
        {scorerLine(goals, names)}
      </p>
    </div>
  )
  return (
    <div className="rounded-lg bg-foreground p-10 text-white">
      <div className="mb-8 flex items-center justify-between text-sm text-nav-muted">
        <span className="flex items-center gap-3">
          <span className="rounded-full bg-accent px-2 py-0.5 text-xs font-semibold text-accent-foreground">Final</span>
          {fmtDayMonthYear(final.local_date)} · {final.stadium.name} · {fmtInt(final.attendance)} pessoas
        </span>
        <Link to={`/matches/${final.match_id}`} className="font-medium text-white">Ver súmula →</Link>
      </div>
      <div className="flex items-start">
        {side(final.home, details.data?.home_team.goals ?? [])}
        <div className="px-8 text-center">
          <div className="font-display-title text-[96px] leading-[88px]">
            <span className={final.home.team_id === champ ? 'text-accent' : ''}>{final.regular_score.home}</span> – <span className={final.away.team_id === champ ? 'text-accent' : ''}>{final.regular_score.away}</span>
          </div>
          <p className="mt-2 text-sm text-nav-muted">
            {final.result_type === 3 || final.result_type === 2 ? 'Prorrogação' : 'Tempo normal'}
            {pen ? ` · ${pen.home}–${pen.away} nos pênaltis` : ''}
          </p>
        </div>
        {side(final.away, details.data?.away_team.goals ?? [])}
      </div>
    </div>
  )
}

export default function SeasonOverview() {
  const seasonId = Number(useParams().seasonId)
  const overview = useOverview(seasonId)
  const scorers = useTopScorers(seasonId)
  const matches = useMatches(seasonId)
  const { season } = useEdition(seasonId)
  const stats = overview.data?.stats
  const final = matches.data?.find((m) => m.stage.name === 'Final')
  const championId = season?.champion?.team_id ?? (final ? winnerOf(final) ?? undefined : undefined)
  const champPath = championId ? (matches.data ?? []).filter((m) => m.home_team.team_id === championId || m.away_team.team_id === championId) : []
  const stadiums = new Set((matches.data ?? []).map((m) => m.stadium.stadium_id)).size

  const phases = (overview.data?.stages ?? []).map((st) => ({
    st,
    count: (matches.data ?? []).filter((m) => m.stage_id === st.stage_id).length,
  }))

  const numbers: [string, string][] = stats
    ? [
        ['Gols', fmtInt(stats.goals_scored)],
        ['Média por jogo', fmtDec(stats.goals_per_match)],
        ['Jogos', fmtInt(stats.matches_played)],
        ['Público total', `${fmtDec((overview.data?.total_attendance ?? 0) / 1_000_000)} mi`],
        ['Seleções · Estádios', `${stats.qualified_teams} · ${stadiums}`],
      ]
    : []

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-10 flex gap-12">
        <div className="w-[852px]">{final && <FinalCard final={final} seasonId={seasonId} championId={championId} />}</div>
        <section className="flex-1">
          <SectionHeading title="A edição em números" />
          {numbers.map(([label, value]) => (
            <div key={label} className="flex items-baseline justify-between border-b border-border py-3">
              <span className="text-sm text-muted-foreground">{label}</span>
              <span className="font-display-title text-[40px] leading-none">{value}</span>
            </div>
          ))}
        </section>
      </div>

      <div className="page-x mt-12 flex gap-12">
        <section className="w-[402px]">
          <SectionHeading title="Artilharia" />
          <ol>
            {(scorers.data ?? []).slice(0, 5).map((s, i) => (
              <li key={s.player_id} className="flex h-14 items-center gap-3 border-b border-border">
                <span className="w-5 text-sm text-muted-foreground">{i + 1}</span>
                <Flag code={s.team.country_code} />
                <div className="flex-1">
                  <div className="text-sm font-semibold">{s.player.short_name || s.player.name}</div>
                  <div className="text-xs text-muted-foreground">{teamName(s.team)} · {s.assists} assist.</div>
                </div>
                <span className="font-display text-[32px] font-extrabold">{s.goals}</span>
              </li>
            ))}
          </ol>
        </section>
        <section className="w-[402px]">
          <SectionHeading title="Fases" note={`${phases.length} fases`} />
          <ul>
            {phases.map(({ st, count }) => (
              <li key={st.stage_id} className="flex h-14 items-center justify-between border-b border-border">
                <div>
                  <div className="text-sm font-semibold">{stageName(st)}</div>
                  <div className="text-xs text-muted-foreground">{fmtDayMonth(st.start_date)} – {fmtDayMonth(st.end_date)}</div>
                </div>
                <span className="rounded-full bg-muted px-2 py-0.5 text-xs font-semibold">{count} {count === 1 ? 'jogo' : 'jogos'}</span>
              </li>
            ))}
          </ul>
        </section>
        <div className="flex-1">
          {championId && <ChampionPath title="Campanha da campeã" teamId={championId} matches={champPath} />}
        </div>
      </div>
    </main>
  )
}
