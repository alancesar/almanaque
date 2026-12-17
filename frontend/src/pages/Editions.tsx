import { Link } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { Skeleton } from '@/components/ui/skeleton'
import { useCompetitions, useCompetitionSeasons } from '@/lib/api'
import { competitionName, hostName, seasonYear, teamName } from '@/lib/format'
import type { SeasonSummary } from '@/lib/types'

function EditionCard({ s, latest, championLabel }: { s: SeasonSummary; latest: boolean; championLabel: string }) {
  return (
    <Link
      to={`/seasons/${s.season_id}`}
      className="flex flex-col gap-4 rounded-[10px] border border-border p-5 transition-colors hover:bg-muted/50"
    >
      <div className="flex items-center justify-between">
        <span className="font-display-title text-[56px] leading-[56px]">{seasonYear(s.start_date)}</span>
        {latest && <Badge className="bg-accent text-accent-foreground">Mais recente</Badge>}
        {s.upcoming && <Badge variant="secondary">Em breve</Badge>}
      </div>
      <span className="text-sm text-muted-foreground">{s.hosts.map((h) => hostName(h)).join(', ') || '—'}</span>
      <div className="flex flex-col gap-1.5 border-t border-border pt-4">
        <span className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">{championLabel}</span>
        <span className="flex h-6 items-center gap-2.5 text-[15px] font-semibold">
          {s.champion ? (
            <>
              <Flag code={s.champion.country_code} />
              {teamName(s.champion)}
            </>
          ) : (
            <span className="font-normal text-muted-foreground">—</span>
          )}
        </span>
      </div>
    </Link>
  )
}

function EditionRow({ s, latest, championLabel }: { s: SeasonSummary; latest: boolean; championLabel: string }) {
  const hosts = s.hosts.map((h) => hostName(h)).join(', ')

  return (
    <Link
      to={`/seasons/${s.season_id}`}
      className="flex min-h-[72px] items-center gap-3.5 border-b border-border py-3 transition-colors hover:bg-muted/50"
    >
      <span className="font-display-title w-16 shrink-0 text-[32px] leading-none">{seasonYear(s.start_date)}</span>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <span className="text-sm leading-[18px] text-foreground">{hosts || '—'}</span>
          {latest && <Badge className="bg-accent text-accent-foreground">Mais recente</Badge>}
          {s.upcoming && <Badge variant="secondary">Em breve</Badge>}
        </div>
        <div className="flex items-center gap-2 text-[13px] leading-4">
          {s.champion ? (
            <span className="inline-flex min-w-0 items-center gap-2 font-semibold text-foreground">
              <Flag code={s.champion.country_code} w={18} h={12} />
              <span className="truncate">{teamName(s.champion)}</span>
            </span>
          ) : (
            <span className="text-muted-foreground">{championLabel} —</span>
          )}
        </div>
      </div>
      <span className="shrink-0 text-muted-foreground" aria-hidden="true">→</span>
    </Link>
  )
}

export default function Editions() {
  const competitions = useCompetitions()
  const compList = competitions.data ?? []
  const seasonQueries = useCompetitionSeasons(compList.map((c) => c.competition_id))

  return (
    <main className="page-x pb-16">
      <div className="pt-6">
        <Crumbs items={[{ label: 'Início', to: '/' }, { label: 'Edições' }]} />
      </div>
      <h1 className="font-display-title pb-7 pt-4 text-[56px] leading-[52px] md:pb-10 md:text-[96px] md:leading-[88px]">Edições</h1>

      {competitions.isLoading && <Skeleton className="h-64 w-full" />}
      {compList.map((c, i) => {
        const query = seasonQueries[i]
        const list = [...(query?.data ?? [])].sort((a, b) => b.start_date.localeCompare(a.start_date))
        // "Mais recente" is the latest edition that has started, not an upcoming one.
        const latestStartedId = list.find((s) => !s.upcoming)?.season_id
        const championLabel = c.gender === 2 ? 'Campeã' : 'Campeão'
        return (
          <section key={c.competition_id} className="pb-10">
            <div className="flex items-baseline justify-between gap-3 border-b-2 border-foreground pb-3 md:pb-4">
              <h2 className="min-w-0 text-base font-semibold leading-5 md:text-xl md:leading-7">
                <Link to={`/competitions/${c.competition_id}`} className="hover:underline">
                  {competitionName(c.name)}
                </Link>
              </h2>
              {list.length > 0 && (
                <span className="shrink-0 whitespace-nowrap text-right text-[13px] text-muted-foreground md:text-sm">
                  {list.length === 1 ? '1 edição' : `${list.length} edições`} · {seasonYear(list[list.length - 1].start_date)} a {seasonYear(list[0].start_date)}
                </span>
              )}
            </div>
            {query?.isLoading ? (
              <Skeleton className="mt-6 h-48 w-full" />
            ) : (
              <>
                <div className="md:hidden">
                  {list.map((s) => (
                    <EditionRow
                      key={s.season_id}
                      s={s}
                      latest={s.season_id === latestStartedId}
                      championLabel={championLabel}
                    />
                  ))}
                </div>
                <div className="hidden gap-6 pt-6 md:grid md:grid-cols-2 xl:grid-cols-4">
                  {list.map((s) => (
                    <EditionCard
                      key={s.season_id}
                      s={s}
                      latest={s.season_id === latestStartedId}
                      championLabel={championLabel}
                    />
                  ))}
                </div>
              </>
            )}
          </section>
        )
      })}
    </main>
  )
}
