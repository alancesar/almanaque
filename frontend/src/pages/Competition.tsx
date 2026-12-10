import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { useBracket, useCompetitions, useOverview, useSeasons, useTeam } from '@/lib/api'
import { competitionName, fmtInt, regionName, seasonYear, teamName, winnerOf } from '@/lib/format'
import type { SeasonSummary } from '@/lib/types'

const COLS = 'grid grid-cols-[110px_372px_240px_150px_200px_80px_80px_48px] items-center'

function Row({ s, first }: { s: SeasonSummary; first: boolean }) {
  const overview = useOverview(s.season_id)
  const bracket = useBracket(s.season_id)
  const final = bracket.data?.find((st) => st.stage.name === 'Final')?.matches[0]
  const winner = final ? winnerOf(final) : null
  const viceId = final ? (final.home_team.team_id === winner ? final.away_team.team_id : final.home_team.team_id) : 0
  const vice = useTeam(viceId)
  const pen = final?.penalty_shootout_score
  const extra = final?.result_type === 3
  const stats = overview.data?.stats
  const note = 'ml-1 font-sans text-xs font-normal text-muted-foreground'

  return (
    <Link to={`/seasons/${s.season_id}`} className={`${COLS} h-[68px] border-b border-border hover:bg-muted/50`}>
      <span className="font-display-title text-[34px]">{seasonYear(s.start_date)}</span>
      <span className="flex items-center gap-2 text-sm">
        {s.hosts.map((h) => regionName(h.iso_2_code)).join(', ')}
        {first && <Badge className="bg-accent text-accent-foreground">Mais recente</Badge>}
      </span>
      <span className="flex items-center gap-2 text-sm font-semibold">
        {s.champion ? (
          <>
            <Flag code={s.champion.country_code} />
            {teamName(s.champion)}
          </>
        ) : (
          <span className="font-normal text-muted-foreground">—</span>
        )}
      </span>
      <span className="font-display text-xl font-extrabold">
        {final ? `${final.regular_score.home} – ${final.regular_score.away}` : '—'}
        {pen ? <span className={note}>({pen.home}–{pen.away} p)</span> : extra ? <span className={note}>(prorr.)</span> : null}
      </span>
      <span className="flex items-center gap-2 text-sm text-muted-foreground">
        {vice.data && (
          <>
            <Flag code={vice.data.country_code} />
            {teamName(vice.data)}
          </>
        )}
      </span>
      <span className="text-sm">{stats?.goals_scored ? fmtInt(stats.goals_scored) : '—'}</span>
      <span className="text-sm">{stats?.matches_played ? fmtInt(stats.matches_played) : '—'}</span>
      <span className="text-right text-muted-foreground">→</span>
    </Link>
  )
}

export default function Competition() {
  const { competitionId } = useParams()
  const id = Number(competitionId)
  const competitions = useCompetitions()
  const competition = competitions.data?.find((c) => c.competition_id === id)
  const seasons = useSeasons(id)
  const [all, setAll] = useState(false)
  const list = seasons.data ?? []
  const shown = all ? list : list.slice(0, 7)

  const titles = new Map<string, { n: number; team: NonNullable<SeasonSummary['champion']> }>()
  for (const s of list) {
    if (!s.champion) continue
    const cur = titles.get(s.champion.country_code)
    titles.set(s.champion.country_code, { n: (cur?.n ?? 0) + 1, team: s.champion })
  }
  const ranking = [...titles.values()].sort((a, b) => b.n - a.n).slice(0, 6)
  const firstYear = list.length ? seasonYear(list[list.length - 1].start_date) : undefined
  const lastHiddenYear = list.length > 7 ? seasonYear(list[7].start_date) : firstYear
  const lastChampionYear = list.find((s) => s.champion)
  const compTitle = competition ? competitionName(competition.name) : 'Competição'
  const championHeader = competition?.gender === 2 ? 'Campeã' : 'Campeão'

  return (
    <main className="page-x pb-16">
      <div className="pt-6">
        <Crumbs items={[{ label: 'Competições', to: '/' }, { label: compTitle }]} />
      </div>
      <div className="flex items-end justify-between pb-8 pt-4">
        <h1 className="font-display-title text-[88px] leading-[88px]">{compTitle}</h1>
        <div>
          <div className="flex gap-4">
            {ranking.map((r) => (
              <div key={r.team.country_code} className="flex flex-col items-center gap-1">
                <Flag code={r.team.country_code} w={28} h={19} />
                <span className="font-display text-xl font-extrabold">{r.n}</span>
              </div>
            ))}
          </div>
          {lastChampionYear && (
            <p className="mt-1 text-right text-xs text-muted-foreground">títulos até {seasonYear(lastChampionYear.start_date)}</p>
          )}
        </div>
      </div>

      <div className={`${COLS} border-b-2 border-foreground pb-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground`}>
        <span>Ano</span><span>Sede</span><span>{championHeader}</span><span>Final</span><span>Vice</span><span>Gols</span><span>Jogos</span><span />
      </div>
      {shown.map((s, i) => (
        <Row key={s.season_id} s={s} first={i === 0} />
      ))}
      {!all && list.length > 7 && (
        <div className="pt-6">
          <Button variant="outline" onClick={() => setAll(true)}>
            Mostrar edições de {firstYear} a {lastHiddenYear}
          </Button>
        </div>
      )}
    </main>
  )
}
