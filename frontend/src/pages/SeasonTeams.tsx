import { useEffect, useRef, useState } from 'react'
import { Check, Plus } from 'lucide-react'
import { Link, useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { TeamCompare } from '@/components/TeamCompare'
import { Select, SelectContent, SelectGroup, SelectItem, SelectLabel, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useSeasonTeams, useStandings, useTeamProfiles } from '@/lib/api'
import { groupName, teamName } from '@/lib/format'
import { availableAxes, fmtMetric, metricLabel, metricOf, MIN_RADAR_AXES, percentile, sharedAxes, sortOptions, teamsCount } from '@/lib/teamProfile'
import type { SeasonTeam, TeamProfile } from '@/lib/types'

const CAMPAIGN = 'campaign'
const MAX_COMPARED = 2

// The value of the metric the list is sorted by, on the card: the reason for the order.
function SortedMetric({ metric, profile }: { metric: string; profile?: TeamProfile }) {
  const m = profile && metricOf(profile, metric)
  if (!m) {
    return (
      <div>
        <div className="text-xs text-muted-foreground">{metricLabel(metric)}</div>
        <div className="mt-1 font-display-title text-2xl leading-none text-muted-foreground" title="Sem dado nesta edição">—</div>
      </div>
    )
  }
  return (
    <div>
      <div className="text-xs text-muted-foreground">{metricLabel(metric)}</div>
      <div className="mt-1 flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <span className="whitespace-nowrap font-display-title text-2xl leading-none">{fmtMetric(m)}</span>
        <span className="whitespace-nowrap font-mono text-xs text-muted-foreground">Nº {m.rank} de {m.of}</span>
      </div>
      <span aria-hidden className="mt-2 block h-1.5 rounded-full bg-muted">
        <span className="block h-full rounded-full bg-foreground" style={{ width: `${percentile(m.rank, m.of)}%` }} />
      </span>
    </div>
  )
}

export default function SeasonTeams() {
  const seasonId = Number(useParams().seasonId)
  const teams = useSeasonTeams(seasonId)
  const standings = useStandings(seasonId)
  const profiles = useTeamProfiles(seasonId).data ?? []
  const [sort, setSort] = useState(CAMPAIGN)
  const [compared, setCompared] = useState<number[]>([])
  const [compareVisible, setCompareVisible] = useState(false)
  const compareRef = useRef<HTMLElement>(null)
  const groups = new Map((standings.data ?? []).map((g) => [g.group.group_id, g.group.name]))
  const list = teams.data ?? []

  const byTeam = new Map(profiles.map((p) => [p.team.team_id, p]))
  const options = sortOptions(profiles)
  const axes = availableAxes(profiles)
  // The radar needs enough axes to be a profile: the 2022 World Cup has too few.
  const canCompare = axes.length >= MIN_RADAR_AXES
  // A sort left over from another edition falls back to the campaign.
  const metric = options.some((o) => o.metrics.some((m) => m.key === sort)) ? sort : CAMPAIGN

  const rankOf = (t: SeasonTeam) => {
    const p = byTeam.get(t.team_id)
    return (p && metricOf(p, metric)?.rank) ?? Infinity
  }
  // Teams without the metric go last, in the order they came.
  const shown = metric === CAMPAIGN ? list : [...list].sort((x, y) => (rankOf(x) === rankOf(y) ? 0 : rankOf(x) < rankOf(y) ? -1 : 1))

  const toggle = (id: number) =>
    setCompared((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id].slice(-MAX_COMPARED)))
  const pair = compared.map((id) => byTeam.get(id)).filter((p): p is TeamProfile => !!p)
  const pairAxes = pair.length === MAX_COMPARED ? sharedAxes(axes, pair[0], pair[1]) : []
  const hasCompare = canCompare && pair.length === MAX_COMPARED
  const hasSelection = canCompare && compared.length > 0
  const showCompareBar = hasSelection && !(hasCompare && compareVisible)
  const status =
    pair.length === MAX_COMPARED ? `${MAX_COMPARED} selecionadas` : `${compared.length} de ${MAX_COMPARED} selecionadas · escolha mais um time`

  useEffect(() => {
    if (!hasCompare || typeof IntersectionObserver === 'undefined') return
    const el = compareRef.current
    if (!el) return
    const observer = new IntersectionObserver(
      ([entry]) => setCompareVisible(entry?.isIntersecting ?? false),
      { threshold: 0 },
    )
    observer.observe(el)
    return () => {
      observer.disconnect()
      setCompareVisible(false)
    }
  }, [hasCompare])

  return (
    <main className={hasSelection ? 'pb-28 md:pb-16' : 'pb-16'}>
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-10">
        <SectionHeading title="Seleções" note={`${list.length} seleções`} />

        <div className="mt-4 flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
          <div className="flex items-center gap-3 text-sm text-muted-foreground">
            {profiles.length > 0 && (
              <span>
                Valores por jogo · posição entre {teamsCount(profiles[0])} seleções
                {canCompare && ` · marque até ${MAX_COMPARED} times para comparar`}
              </span>
            )}
            {canCompare && compared.length > 0 && (
              <span className="hidden items-center gap-3 md:flex">
                <span className="text-foreground">{status}</span>
                <button type="button" onClick={() => setCompared([])} className="font-semibold underline-offset-2 hover:underline focus-visible:outline-2 focus-visible:outline-foreground">
                  Limpar
                </button>
              </span>
            )}
          </div>
          <div className="ml-auto flex max-w-full min-w-0 items-center gap-1.5 text-sm text-muted-foreground">
            <span id="season-teams-sort" className="shrink-0">Ordenar:</span>
            <Select value={metric} onValueChange={setSort}>
              <SelectTrigger
                aria-labelledby="season-teams-sort"
                className="w-auto min-w-0 max-w-full gap-2 border-0 bg-transparent px-1 font-semibold text-foreground shadow-none data-[size=default]:h-11 md:data-[size=default]:h-9 dark:bg-transparent dark:hover:bg-transparent"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={CAMPAIGN}>Campanha</SelectItem>
                {options.map((o) => (
                  <SelectGroup key={o.group}>
                    <SelectLabel>{o.label}</SelectLabel>
                    {o.metrics.map((m) => (
                      <SelectItem key={m.key} value={m.key}>{m.label}</SelectItem>
                    ))}
                  </SelectGroup>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>

        {hasCompare && <TeamCompare ref={compareRef} axes={pairAxes} a={pair[0]} b={pair[1]} />}

        <div className="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {shown.map((t) => {
            const group = t.group_id ? groups.get(t.group_id) : undefined
            const profile = byTeam.get(t.team_id)
            const on = compared.includes(t.team_id)
            return (
              <div key={t.team_id} className="relative">
                <Link
                  to={`/seasons/${seasonId}/teams/${t.team_id}`}
                  className={`flex h-full flex-col gap-4 rounded-lg border border-border p-5 hover:bg-muted/50 ${canCompare ? 'pb-20 md:pb-16' : ''} ${on ? 'ring-2 ring-foreground' : ''}`}
                >
                  <div className="flex items-start justify-between gap-2">
                    <Flag code={t.country_code} w={64} h={44} />
                    {t.champion && (
                      <span className="shrink-0 rounded-full bg-accent px-2 py-0.5 text-xs font-semibold text-accent-foreground">CAMPEÃ</span>
                    )}
                  </div>
                  <div className="min-w-0">
                    <div className="font-display-title text-[22px] leading-none">{teamName(t)}</div>
                    <div className="mt-1 text-xs text-muted-foreground">
                      {t.display_name || t.association_code} · {t.confederation_code}
                    </div>
                  </div>
                  {metric !== CAMPAIGN && <SortedMetric metric={metric} profile={profile} />}
                  {group && t.played > 0 ? (
                    <div className="mt-auto flex flex-wrap items-center justify-between gap-x-2 gap-y-1 border-t border-border pt-3 text-xs text-muted-foreground">
                      <span className="whitespace-nowrap">{groupName(group)} · {t.position}º</span>
                      <span className="whitespace-nowrap">
                        {t.won}V {t.drawn}E {t.lost}D · <b className="whitespace-nowrap text-foreground">{t.points} pts</b>
                      </span>
                    </div>
                  ) : t.played === 0 ? (
                    // Qualified, but no match of the edition has been played yet.
                    <div className="mt-auto flex flex-wrap items-center gap-x-1 gap-y-1 border-t border-border pt-3 text-xs text-muted-foreground">
                      {group && <span className="whitespace-nowrap">{groupName(group)} ·</span>}
                      <b className="whitespace-nowrap text-foreground">Classificada</b>
                    </div>
                  ) : (
                    <div className="mt-auto border-t border-border pt-3 text-xs text-muted-foreground">Sem fase de grupos</div>
                  )}
                </Link>
                {/* A sibling of the link, not a child: a button inside a link is not valid HTML. */}
                {canCompare && (
                  <button
                    type="button"
                    aria-pressed={on}
                    disabled={!profile}
                    onClick={() => toggle(t.team_id)}
                    className={`absolute bottom-4 right-5 inline-flex min-h-11 items-center gap-1.5 rounded-md border px-3 text-xs font-semibold md:min-h-8 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-foreground disabled:cursor-not-allowed disabled:opacity-40 ${on ? 'border-foreground bg-foreground text-primary-foreground' : 'border-border bg-background hover:bg-muted'}`}
                  >
                    {on ? <Check aria-hidden className="size-3.5" /> : <Plus aria-hidden className="size-3.5" />}
                    {on ? 'Selecionado' : 'Comparar'}
                  </button>
                )}
              </div>
            )
          })}
        </div>

        {showCompareBar && (
          <div
            role="region"
            aria-label="Comparação de seleções"
            className="fixed inset-x-0 bottom-0 z-20 border-t border-border bg-background px-4 pt-3 pb-[calc(0.75rem+env(safe-area-inset-bottom))] text-sm md:hidden"
          >
            <div className="mx-auto flex max-w-[1440px] items-center justify-between gap-3">
              <span className="min-w-0">{status}</span>
              <span className="flex shrink-0 items-center gap-2">
                {hasCompare && (
                  <button
                    type="button"
                    onClick={() => compareRef.current?.scrollIntoView({ behavior: 'smooth' })}
                    className="inline-flex min-h-11 items-center rounded-md bg-foreground px-3.5 text-xs font-semibold text-primary-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-foreground"
                  >
                    Comparar
                  </button>
                )}
                <button
                  type="button"
                  onClick={() => setCompared([])}
                  className="inline-flex min-h-11 items-center rounded-md border border-border bg-background px-3.5 text-xs font-semibold hover:bg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-foreground"
                >
                  Limpar
                </button>
              </span>
            </div>
          </div>
        )}
        <p className="mt-6 text-xs text-muted-foreground">
          Técnico e retrospecto completo dependem de uma 2ª fonte (a FIFA não fornece).
        </p>
      </div>
    </main>
  )
}
