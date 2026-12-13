import { Link } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { SectionHeading } from '@/components/SectionHeading'
import { Skeleton } from '@/components/ui/skeleton'
import { useCompetitions, useCompetitionSeasons } from '@/lib/api'
import { competitionMeta, competitionName, fmtInt, seasonYear, teamName } from '@/lib/format'
import type { SeasonSummary } from '@/lib/types'

const FEATURED_PLACEHOLDERS = [
  { competition_id: 17, gender: 1, age_type: 7, name: 'FIFA World Cup' },
  { competition_id: 103, gender: 2, age_type: 7, name: "FIFA Women's World Cup" },
] as const

function Stat({ value, label, accent }: { value: string; label: string; accent?: boolean }) {
  return (
    <div>
      <div className={`font-display-title whitespace-nowrap text-[56px] leading-none ${accent ? 'text-accent' : ''}`}>{value}</div>
      <div className="mt-1 text-sm text-nav-muted">{label}</div>
    </div>
  )
}

function topChampion(seasons: SeasonSummary[]): [string, { n: number; name: string }] | undefined {
  const titles = new Map<string, { n: number; name: string }>()
  for (const s of seasons) {
    if (!s.champion) continue
    const cur = titles.get(s.champion.country_code) ?? { n: 0, name: teamName(s.champion) }
    titles.set(s.champion.country_code, { n: cur.n + 1, name: cur.name })
  }
  return [...titles.entries()].sort((a, b) => b[1].n - a[1].n)[0]
}

export default function Home() {
  const competitions = useCompetitions()
  const compList = competitions.data ?? []
  const seasonQueries = useCompetitionSeasons(compList.map((c) => c.competition_id))

  const seasonsByComp = new Map<number, SeasonSummary[]>()
  compList.forEach((c, i) => {
    const data = seasonQueries[i]?.data
    if (data) seasonsByComp.set(c.competition_id, data)
  })

  const allSeasons = [...seasonsByComp.values()].flat()
  const byStartDesc = [...allSeasons].sort((a, b) => b.start_date.localeCompare(a.start_date))
  // The latest edition is the latest one that has started, not an upcoming one.
  const latest = byStartDesc.find((s) => !s.upcoming)
  const earliest = byStartDesc[byStartDesc.length - 1]
  const earliestYear = earliest ? seasonYear(earliest.start_date) : undefined
  const latestYear = latest ? seasonYear(latest.start_date) : undefined
  const primaryComp =
    (latest ? compList.find((c) => c.competition_id === latest.competition_id) : undefined) ?? compList[0]

  const ingestedIds = new Set(compList.map((c) => c.competition_id))
  const placeholders =
    compList.length <= 1 ? FEATURED_PLACEHOLDERS.filter((p) => !ingestedIds.has(p.competition_id)) : []

  const compCount = compList.length
  const countNote = compCount === 1 ? '1 disponível' : `${compCount} disponíveis`
  const singleWithPlaceholder = compList.length === 1 && placeholders.length === 1

  return (
    <main>
      <section className="border-b border-border">
        <div className="page-x flex items-end justify-between pb-14 pt-[72px]">
          <div>
            <p className="mb-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              Dados oficiais da FIFA
              {earliestYear && latestYear
                ? ` · ${earliestYear === latestYear ? earliestYear : `${earliestYear} – ${latestYear}`}`
                : ''}
            </p>
            <h1 className="font-display-title text-hero leading-[104px] tracking-[-0.01em]">
              Cada jogo.<br />Cada gol.<br />
              {earliestYear ? `Desde ${earliestYear}` : 'Na história'}
              <span className="text-accent">.</span>
            </h1>
          </div>
          <div className="w-[360px] pb-3">
            <p className="mb-6 text-base text-muted-foreground">
              Navegue por competições, edições e partidas: placares, escalações, gols, cartões e substituições, minuto a minuto.
            </p>
            <div className="flex gap-3">
              {latest && (
                <Button asChild>
                  <Link to={`/seasons/${latest.season_id}`}>Ver edição {seasonYear(latest.start_date)}</Link>
                </Button>
              )}
              {primaryComp && (
                <Button variant="outline" asChild>
                  <Link to={`/competitions/${primaryComp.competition_id}`}>Todas as edições</Link>
                </Button>
              )}
            </div>
          </div>
        </div>
      </section>

      <section className="page-x py-12">
        <SectionHeading title="Competições" note={countNote} />
        <div className={singleWithPlaceholder ? 'mt-6 flex gap-6' : 'mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2'}>
          {competitions.isLoading && <Skeleton className="h-[252px] w-full" />}
          {compList.map((c) => {
            const top = topChampion(seasonsByComp.get(c.competition_id) ?? [])
            const meta = competitionMeta(c.gender, c.age_type)
            const champLabel = c.gender === 2 ? 'maior campeã' : 'maior campeão'
            return (
              <Link
                key={c.competition_id}
                to={`/competitions/${c.competition_id}`}
                className={`flex min-h-[252px] flex-col justify-between gap-6 rounded-lg bg-ink p-8 text-white ${singleWithPlaceholder ? 'flex-[2]' : ''}`}
              >
                <div>
                  {meta && <p className="text-xs font-semibold uppercase tracking-wide text-accent">{meta}</p>}
                  <h3 className="font-display-title mt-2 text-[44px] leading-none">{competitionName(c.name)}</h3>
                </div>
                <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-4">
                  <div className="flex flex-wrap gap-x-10 gap-y-4">
                    <Stat value={fmtInt(c.seasons)} label={c.seasons === 1 ? 'edição' : 'edições'} />
                    <Stat value={fmtInt(c.matches)} label={c.matches === 1 ? 'jogo' : 'jogos'} />
                    <Stat value={fmtInt(c.goals)} label={c.goals === 1 ? 'gol' : 'gols'} />
                    {top && <Stat value={`${top[0]} ${top[1].n}×`} label={champLabel} accent />}
                  </div>
                  <span className="text-sm font-medium">Ver edições →</span>
                </div>
              </Link>
            )
          })}
          {!competitions.isLoading &&
            placeholders.map((p) => (
              <div
                key={p.competition_id}
                className={`flex h-[252px] flex-col justify-between rounded-lg border border-dashed border-muted-foreground/40 p-8 ${singleWithPlaceholder ? 'flex-1' : ''}`}
              >
                <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                  {competitionMeta(p.gender, p.age_type)}
                </p>
                <div>
                  <h3 className="font-display-title mb-3 text-[28px] leading-none text-muted-foreground">
                    {competitionName(p.name)}
                  </h3>
                  <Badge variant="secondary">Ainda não importada</Badge>
                </div>
              </div>
            ))}
        </div>
      </section>
    </main>
  )
}
