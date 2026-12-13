import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { Skeleton } from '@/components/ui/skeleton'
import { useTeamSummaries } from '@/lib/api'
import { fmtInt, teamName } from '@/lib/format'
import type { TeamSummary } from '@/lib/types'
import { cn } from '@/lib/utils'

const CONFEDERATIONS = ['UEFA', 'CONMEBOL', 'CAF', 'AFC', 'CONCACAF', 'OFC']

const SORTS = {
  editions: { label: 'Participações', cmp: (a: TeamSummary, b: TeamSummary) => b.editions - a.editions || b.titles - a.titles },
  titles: { label: 'Títulos', cmp: (a: TeamSummary, b: TeamSummary) => b.titles - a.titles || b.editions - a.editions },
  name: { label: 'Nome', cmp: (a: TeamSummary, b: TeamSummary) => teamName(a).localeCompare(teamName(b), 'pt-BR') },
}

type SortKey = keyof typeof SORTS

function chip(active: boolean) {
  return cn(
    'shrink-0 rounded-full border px-3.5 py-1.5 text-[13px] font-medium transition-colors',
    active ? 'border-foreground bg-foreground font-semibold text-background' : 'border-border hover:bg-muted/50',
  )
}

function TeamCard({ t }: { t: TeamSummary }) {
  return (
    <Link
      to={`/teams/${t.team_id}`}
      className="flex items-center gap-3.5 rounded-[10px] border border-border p-3.5 transition-colors hover:bg-muted/50 md:flex-col md:items-stretch md:gap-4 md:p-5"
    >
      <div className="flex items-start justify-between">
        <Flag code={t.country_code} w={48} h={32} />
        {t.titles > 0 && (
          <span className="hidden rounded-full bg-accent px-2 py-0.5 text-xs font-semibold text-accent-foreground md:inline">
            {t.titles} {t.titles > 1 ? 'TÍTULOS' : 'TÍTULO'}
          </span>
        )}
      </div>
      <div className="min-w-0 flex-1">
        <div className="font-display-title text-2xl leading-none md:text-[28px]">{teamName(t)}</div>
        <div className="mt-1 text-xs text-muted-foreground">
          <span className="hidden md:inline">{t.confederation_code} · </span>
          {t.editions} {t.editions > 1 ? 'edições' : 'edição'}
          {t.last_title_year > 0 && <span className="hidden md:inline"> · Campeão {t.last_title_year}</span>}
          <span className="md:hidden"> · {t.won}V {t.drawn}E {t.lost}D</span>
        </div>
      </div>
      {t.titles > 0 && (
        <span className="rounded-full bg-accent px-2 py-0.5 text-xs font-semibold text-accent-foreground md:hidden">
          {t.titles} {t.titles > 1 ? 'TÍTULOS' : 'TÍTULO'}
        </span>
      )}
      <div className="hidden justify-between border-t border-border pt-3 text-xs text-muted-foreground md:flex">
        <span>{t.won}V {t.drawn}E {t.lost}D</span>
        <span>GP {fmtInt(t.goals_for)} · GC {fmtInt(t.goals_against)}</span>
      </div>
    </Link>
  )
}

export default function Teams() {
  const teams = useTeamSummaries()
  const [confederation, setConfederation] = useState('')
  const [query, setQuery] = useState('')
  const [sort, setSort] = useState<SortKey>('editions')

  const list = useMemo(() => {
    const q = query.trim().toLocaleLowerCase('pt-BR')
    return (teams.data ?? [])
      .filter((t) => !confederation || t.confederation_code === confederation)
      .filter((t) => !q || teamName(t).toLocaleLowerCase('pt-BR').includes(q) || t.name.toLowerCase().includes(q))
      .sort(SORTS[sort].cmp)
  }, [teams.data, confederation, query, sort])

  const total = teams.data?.length ?? 0

  return (
    <main className="pb-16">
      <div className="page-x border-b border-border pb-4 pt-6 md:pb-10 md:pt-10">
        <Crumbs items={[{ label: 'Início', to: '/' }, { label: 'Times' }]} />
        <div className="flex items-end justify-between pt-4 md:pt-5">
          <h1 className="font-display-title text-[56px] leading-[52px] md:text-[96px] md:leading-[88px]">Times</h1>
          {total > 0 && (
            <span className="hidden text-sm text-muted-foreground md:block">Copa do Mundo FIFA · {total} seleções</span>
          )}
        </div>
      </div>

      <div className="page-x mt-4 flex flex-col gap-4 md:mt-8 md:gap-6">
        <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
          <div className="-mx-4 flex gap-2 overflow-x-auto px-4 md:mx-0 md:px-0">
            <button type="button" className={chip(!confederation)} onClick={() => setConfederation('')}>
              Todas
            </button>
            {CONFEDERATIONS.map((c) => (
              <button key={c} type="button" className={chip(confederation === c)} onClick={() => setConfederation(c)}>
                {c}
              </button>
            ))}
          </div>
          <div className="flex items-center gap-4">
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Filtrar por nome…"
              aria-label="Filtrar por nome"
              className="h-9 w-full rounded-md border border-border bg-background px-3 text-sm md:w-60"
            />
            <label className="hidden items-center gap-1.5 whitespace-nowrap text-sm text-muted-foreground md:flex">
              Ordenar:
              <select
                value={sort}
                onChange={(e) => setSort(e.target.value as SortKey)}
                className="bg-transparent font-semibold text-foreground"
              >
                {Object.entries(SORTS).map(([k, v]) => (
                  <option key={k} value={k}>{v.label}</option>
                ))}
              </select>
            </label>
          </div>
        </div>

        {teams.isLoading ? (
          <Skeleton className="h-64 w-full" />
        ) : list.length === 0 ? (
          <p className="py-10 text-center text-sm text-muted-foreground">Nenhum time encontrado.</p>
        ) : (
          <div className="grid grid-cols-1 gap-3 md:grid-cols-2 md:gap-4 xl:grid-cols-4">
            {list.map((t) => (
              <TeamCard key={t.team_id} t={t} />
            ))}
          </div>
        )}
      </div>
    </main>
  )
}
