import { Link } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { Skeleton } from '@/components/ui/skeleton'
import { useCompetitions, useCompetitionSeasons } from '@/lib/api'
import { competitionName, hostName, seasonYear, teamName } from '@/lib/format'
import type { SeasonSummary } from '@/lib/types'

function EditionCard({ s, latest }: { s: SeasonSummary; latest: boolean }) {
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
        <span className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Campeão</span>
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

export default function Editions() {
  const competitions = useCompetitions()
  const compList = competitions.data ?? []
  const seasonQueries = useCompetitionSeasons(compList.map((c) => c.competition_id))

  return (
    <main className="page-x pb-16">
      <div className="pt-6">
        <Crumbs items={[{ label: 'Início', to: '/' }, { label: 'Edições' }]} />
      </div>
      <h1 className="font-display-title pb-10 pt-4 text-[56px] leading-[52px] md:text-[96px] md:leading-[88px]">Edições</h1>

      {competitions.isLoading && <Skeleton className="h-64 w-full" />}
      {compList.map((c, i) => {
        const query = seasonQueries[i]
        const list = [...(query?.data ?? [])].sort((a, b) => b.start_date.localeCompare(a.start_date))
        // "Mais recente" is the latest edition that has started, not an upcoming one.
        const latestStartedId = list.find((s) => !s.upcoming)?.season_id
        return (
          <section key={c.competition_id} className="pb-10">
            <div className="flex items-baseline justify-between border-b-2 border-foreground pb-3 md:pb-4">
              <Link to={`/competitions/${c.competition_id}`} className="text-base font-semibold hover:underline md:text-xl">
                {competitionName(c.name)}
              </Link>
              {list.length > 0 && (
                <span className="text-[13px] text-muted-foreground md:text-sm">
                  {list.length} edições · {seasonYear(list[list.length - 1].start_date)} a {seasonYear(list[0].start_date)}
                </span>
              )}
            </div>
            {query?.isLoading ? (
              <Skeleton className="mt-6 h-48 w-full" />
            ) : (
              <div className="grid grid-cols-1 gap-3 pt-3 md:grid-cols-2 md:gap-6 md:pt-6 xl:grid-cols-4">
                {list.map((s) => (
                  <EditionCard key={s.season_id} s={s} latest={s.season_id === latestStartedId} />
                ))}
              </div>
            )}
          </section>
        )
      })}
    </main>
  )
}
