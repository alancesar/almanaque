import { Link, useParams } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { useCompetitions, useMatches, useOverview, useSeasons, useTeam } from '@/lib/api'
import { competitionName, finalOf, fmtInt, hostName, seasonYear, teamName, winnerOf } from '@/lib/format'
import type { SeasonSummary } from '@/lib/types'

const COLS = 'grid grid-cols-[110px_372px_240px_150px_200px_80px_80px_48px] items-center'

function Row({ s, first }: { s: SeasonSummary; first: boolean }) {
  const overview = useOverview(s.season_id)
  const matches = useMatches(s.season_id)
  const final = finalOf(matches.data ?? [], s.champion?.team_id)
  const winner = final ? winnerOf(final) : null
  const viceId = final ? (final.home_team.team_id === (s.champion?.team_id ?? winner) ? final.away_team.team_id : final.home_team.team_id) : 0
  const vice = useTeam(viceId)
  const pen = final?.penalty_shootout_score
  const extra = final?.result_type === 3
  const stats = overview.data?.stats
  const note = 'ml-1 font-sans text-xs font-normal text-muted-foreground'

  return (
    <Link to={`/seasons/${s.season_id}`} className={`${COLS} h-[68px] border-b border-border hover:bg-muted/50`}>
      <span className="font-display-title text-[34px]">{seasonYear(s.start_date)}</span>
      <span className="flex items-center gap-2 text-sm">
        {s.hosts.map((h) => hostName(h)).join(', ')}
        {first && <Badge className="bg-accent text-accent-foreground">Mais recente</Badge>}
        {s.upcoming && <Badge variant="secondary">Em breve</Badge>}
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

function MobileRow({ s, first, championLabel }: { s: SeasonSummary; first: boolean; championLabel: string }) {
  const matches = useMatches(s.season_id)
  const final = finalOf(matches.data ?? [], s.champion?.team_id)
  const pen = final?.penalty_shootout_score
  const extra = final?.result_type === 3
  const hosts = s.hosts.map((h) => hostName(h)).join(', ')

  return (
    <Link
      to={`/seasons/${s.season_id}`}
      className="flex min-h-[72px] items-center gap-3.5 border-b border-border py-3 hover:bg-muted/50"
    >
      <span className="font-display-title w-14 shrink-0 text-[32px] leading-none">{seasonYear(s.start_date)}</span>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <span className="text-sm leading-[18px] text-foreground">{hosts || '—'}</span>
          {first && <Badge className="bg-accent text-accent-foreground">Mais recente</Badge>}
          {s.upcoming && <Badge variant="secondary">Em breve</Badge>}
        </div>
        <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[13px] leading-4">
          {s.champion ? (
            <span className="inline-flex min-w-0 items-center gap-1.5 font-semibold text-foreground">
              <Flag code={s.champion.country_code} w={18} h={12} />
              <span className="truncate">{teamName(s.champion)}</span>
            </span>
          ) : (
            <span className="text-muted-foreground">{championLabel} —</span>
          )}
          {final && (
            <span className="whitespace-nowrap font-display text-base font-extrabold leading-none text-foreground">
              {final.regular_score.home} – {final.regular_score.away}
              {pen ? (
                <span className="ml-1 font-sans text-xs font-normal text-muted-foreground">({pen.home}–{pen.away} p)</span>
              ) : extra ? (
                <span className="ml-1 font-sans text-xs font-normal text-muted-foreground">(prorr.)</span>
              ) : null}
            </span>
          )}
        </div>
      </div>
      <span className="shrink-0 text-muted-foreground" aria-hidden="true">→</span>
    </Link>
  )
}

export default function Competition() {
  const { competitionId } = useParams()
  const id = Number(competitionId)
  const competitions = useCompetitions()
  const competition = competitions.data?.find((c) => c.competition_id === id)
  const seasons = useSeasons(id)
  const list = seasons.data ?? []

  const titles = new Map<string, { n: number; team: NonNullable<SeasonSummary['champion']> }>()
  for (const s of list) {
    if (!s.champion) continue
    const cur = titles.get(s.champion.country_code)
    titles.set(s.champion.country_code, { n: (cur?.n ?? 0) + 1, team: s.champion })
  }
  const ranking = [...titles.values()].sort((a, b) => b.n - a.n).slice(0, 6)
  const lastChampionYear = list.find((s) => s.champion)
  // The most recent edition is the latest one that has started, not an upcoming one.
  const latestStartedId = list.find((s) => !s.upcoming)?.season_id
  const compTitle = competition ? competitionName(competition.name) : 'Competição'
  const championHeader = competition?.gender === 2 ? 'Campeã' : 'Campeão'

  return (
    <main className="page-x pb-16">
      <div className="pt-4 md:pt-6">
        <Crumbs items={[{ label: 'Competições', to: '/' }, { label: compTitle }]} />
      </div>
      <div className="flex flex-col items-start gap-4 pb-6 pt-3 md:flex-row md:items-end md:justify-between md:gap-6 md:pb-8 md:pt-4">
        <h1 className="font-display-title min-w-0 text-[52px] leading-[48px] md:text-[88px] md:leading-[88px]">{compTitle}</h1>
        {ranking.length > 0 && (
          <div className="max-w-full shrink-0">
            <div className="flex flex-wrap gap-4">
              {ranking.map((r) => (
                <div key={r.team.country_code} className="flex shrink-0 flex-col items-center gap-1">
                  <Flag code={r.team.country_code} w={28} h={19} />
                  <span className="font-display text-xl font-extrabold">{r.n}</span>
                </div>
              ))}
            </div>
            {lastChampionYear && (
              <p className="mt-1 text-xs text-muted-foreground md:text-right">
                títulos até {seasonYear(lastChampionYear.start_date)}
              </p>
            )}
          </div>
        )}
      </div>

      <div className="md:hidden">
        <div className="flex items-baseline justify-between border-b-2 border-foreground pb-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
          <span>Edições</span>
          {list.length > 0 && (
            <span className="font-normal normal-case tracking-normal">
              {list.length === 1 ? '1 edição' : `${list.length} edições`}
            </span>
          )}
        </div>
        {list.map((s) => (
          <MobileRow key={s.season_id} s={s} first={s.season_id === latestStartedId} championLabel={championHeader} />
        ))}
      </div>

      <div className="hidden overflow-x-auto md:block">
        <div className="min-w-[1280px]">
          <div className={`${COLS} border-b-2 border-foreground pb-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground`}>
            <span>Ano</span><span>Sede</span><span>{championHeader}</span><span>Final</span><span>Vice</span><span>Gols</span><span>Jogos</span><span />
          </div>
          {list.map((s) => (
            <Row key={s.season_id} s={s} first={s.season_id === latestStartedId} />
          ))}
        </div>
      </div>
    </main>
  )
}
