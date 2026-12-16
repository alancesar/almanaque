import { useEffect, useRef } from 'react'
import { NavLink, useLocation, useNavigate } from 'react-router-dom'
import { Crumbs } from './Crumbs'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useCompetitions, useOverview, useSeasons } from '@/lib/api'
import { competitionName, fmtUtcDayMonth, regionName, seasonYear, utcYear } from '@/lib/format'
import type { SeasonSummary } from '@/lib/types'

export function editionTitle(s: SeasonSummary): string {
  const year = seasonYear(s.start_date)
  return s.hosts.length === 1 ? `${regionName(s.hosts[0].iso_2_code)} ${year}` : `Copa ${year}`
}

const TABS = [
  { label: 'Visão geral', to: '' },
  { label: 'Jogos', to: '/matches' },
  { label: 'Grupos', to: '/groups' },
  { label: 'Mata-mata', to: '/knockout' },
  { label: 'Times', to: '/teams' },
  { label: 'Estádios', to: '/stadiums' },
  { label: 'Estatísticas de jogadores', to: '/top-scorers' },
] as const

export function useEdition(seasonId: number) {
  const overview = useOverview(seasonId)
  const competitionId = overview.data?.season.competition_id ?? 0
  const competitions = useCompetitions()
  const competition = competitions.data?.find((c) => c.competition_id === competitionId)
  const seasons = useSeasons(competitionId)
  const list = seasons.data ? [...seasons.data].sort((a, b) => a.start_date.localeCompare(b.start_date)) : []
  const idx = list.findIndex((s) => s.season_id === seasonId)
  return { competition, seasons: list, season: idx >= 0 ? list[idx] : undefined, ordinal: idx + 1 }
}

export function EditionHeader({ seasonId }: { seasonId: number }) {
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const navRef = useRef<HTMLElement>(null)
  const { competition, seasons, season, ordinal } = useEdition(seasonId)
  const base = `/seasons/${seasonId}`
  const year = season ? seasonYear(season.start_date) : undefined

  useEffect(() => {
    const active = navRef.current?.querySelector<HTMLElement>('[aria-current="page"]')
    active?.scrollIntoView({ inline: 'nearest', block: 'nearest' })
  }, [pathname, seasonId])

  return (
    <div className="page-x">
      <div className="hidden pt-6 md:block">
        <Crumbs
          items={[
            { label: 'Competições', to: '/' },
            {
              label: competition ? competitionName(competition.name) : '…',
              to: competition ? `/competitions/${competition.competition_id}` : '/',
            },
            { label: season ? editionTitle(season) : '…' },
          ]}
        />
      </div>
      <div className="flex flex-wrap items-center justify-between gap-2 pb-4 pt-5 md:flex-nowrap md:items-end md:pb-6 md:pt-4">
        <div className="contents md:block md:min-w-0">
          {season && (
            <p className="order-1 min-w-0 flex-1 text-xs font-semibold uppercase tracking-wide text-muted-foreground md:mb-2">
              {competition && <span className="md:hidden">{competitionName(competition.name)} · </span>}
              {ordinal}ª edição
              <span className="hidden md:inline">
                {' '}· {fmtUtcDayMonth(season.start_date)} – {fmtUtcDayMonth(season.end_date)} {utcYear(season.end_date)}
              </span>
            </p>
          )}
          <h1 className="font-display-title order-3 w-full text-[56px] leading-[56px] md:order-none md:w-auto md:text-[88px] md:leading-[88px]">
            {season ? editionTitle(season) : ' '}
          </h1>
        </div>
        <Select value={String(seasonId)} onValueChange={(v) => navigate(`/seasons/${v}`)}>
          <SelectTrigger className="order-2 ml-auto h-9 w-auto min-w-[84px] shrink-0 md:order-none md:ml-0 md:h-10 md:w-[147px]">
            <SelectValue placeholder="Edição">
              {year ? (
                <>
                  <span className="md:hidden">{year}</span>
                  <span className="hidden md:inline">Edição {year}</span>
                </>
              ) : (
                'Edição'
              )}
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            {[...seasons].reverse().map((s) => (
              <SelectItem key={s.season_id} value={String(s.season_id)}>
                Edição {seasonYear(s.start_date)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <nav
        ref={navRef}
        className="-mx-4 flex scroll-px-4 gap-5 overflow-x-auto whitespace-nowrap border-b border-border px-4 text-[15px] font-medium [scrollbar-width:none] md:mx-0 md:scroll-px-0 md:gap-8 md:overflow-visible md:px-0 [&::-webkit-scrollbar]:hidden"
      >
        {TABS.map((t) => (
          <NavLink
            key={t.label}
            to={`${base}${t.to}`}
            end
            className={({ isActive }) =>
              `-mb-px shrink-0 border-b-2 pb-3 ${isActive ? 'border-foreground text-foreground' : 'border-transparent text-muted-foreground hover:text-foreground'}`
            }
          >
            {t.label}
          </NavLink>
        ))}
      </nav>
    </div>
  )
}
