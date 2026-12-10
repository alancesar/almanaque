import { NavLink, useNavigate } from 'react-router-dom'
import { Crumbs } from './Crumbs'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useCompetitions, useOverview, useSeasons } from '@/lib/api'
import { competitionName, fmtDayMonth, regionName, seasonYear } from '@/lib/format'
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
  { label: 'Artilharia', to: '/top-scorers' },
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
  const { competition, seasons, season, ordinal } = useEdition(seasonId)
  const base = `/seasons/${seasonId}`

  return (
    <div className="page-x">
      <div className="pt-6">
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
      <div className="flex items-end justify-between pb-6 pt-4">
        <div>
          {season && (
            <p className="mb-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {ordinal}ª edição · {fmtDayMonth(season.start_date)} – {fmtDayMonth(season.end_date)} {seasonYear(season.end_date)}
            </p>
          )}
          <h1 className="font-display-title text-[88px] leading-[88px]">{season ? editionTitle(season) : ' '}</h1>
        </div>
        <Select value={String(seasonId)} onValueChange={(v) => navigate(`/seasons/${v}`)}>
          <SelectTrigger className="h-10 w-[147px]">
            <SelectValue placeholder="Edição" />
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
      <nav className="flex gap-8 border-b border-border text-[15px] font-medium">
        {TABS.map((t) => (
          <NavLink
            key={t.label}
            to={`${base}${t.to}`}
            end
            className={({ isActive }) =>
              `-mb-px border-b-2 pb-3 ${isActive ? 'border-foreground text-foreground' : 'border-transparent text-muted-foreground hover:text-foreground'}`
            }
          >
            {t.label}
          </NavLink>
        ))}
      </nav>
    </div>
  )
}
