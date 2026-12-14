import { useEffect, useState } from 'react'
import { Link, NavLink, useNavigate } from 'react-router-dom'
import { Moon, Search, Sun } from 'lucide-react'
import { useTheme } from '@/lib/theme'
import { CommandDialog, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { Flag } from '@/components/Flag'
import { useCompetitions, useCompetitionSeasons, usePlayerSearch, useTeamSummaries } from '@/lib/api'
import { competitionName, playerName, seasonYear, teamName } from '@/lib/format'

const SEARCH_DEBOUNCE_MS = 250

function useDebounced(value: string, delay: number) {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(t)
  }, [value, delay])
  return debounced
}

export function TopNav() {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const debouncedQuery = useDebounced(query, SEARCH_DEBOUNCE_MS)
  const navigate = useNavigate()
  const { dark, toggle } = useTheme()
  const competitions = useCompetitions()
  const compList = competitions.data ?? []
  const seasonQueries = useCompetitionSeasons(
    compList.map((c) => c.competition_id),
    open,
  )

  const teams = useTeamSummaries(undefined, open)
  const players = usePlayerSearch(debouncedQuery, open)
  const searchingPlayers = query.trim().length >= 2 && (debouncedQuery !== query || players.isFetching)

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'k' && (e.metaKey || e.ctrlKey)) {
        e.preventDefault()
        setOpen((o) => !o)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  const go = (to: string) => {
    setOpen(false)
    setQuery('')
    navigate(to)
  }

  return (
    <header className="bg-ink text-white">
      <div className="page-x flex h-[52px] items-center justify-between md:h-16">
        <Link to="/" className="flex items-center gap-2.5">
          <span className="size-[22px] rounded-[3px] bg-accent" />
          <span className="font-display-title text-[26px] leading-none tracking-[0.02em]">Almanaque</span>
        </Link>
        <nav className="hidden items-center gap-8 text-sm font-medium md:flex">
          <NavLink to="/" end className={({ isActive }) => (isActive ? 'text-white' : 'text-nav-muted hover:text-white')}>
            Competições
          </NavLink>
          <NavLink to="/editions" className={({ isActive }) => (isActive ? 'text-white' : 'text-nav-muted hover:text-white')}>
            Edições
          </NavLink>
          <NavLink to="/teams" className={({ isActive }) => (isActive ? 'text-white' : 'text-nav-muted hover:text-white')}>
            Times
          </NavLink>
          <NavLink to="/players" className={({ isActive }) => (isActive ? 'text-white' : 'text-nav-muted hover:text-white')}>
            Jogadores
          </NavLink>
        </nav>
        <div className="flex items-center gap-2 md:gap-3">
        <Tooltip>
          <TooltipTrigger asChild>
            <button
              type="button"
              onClick={toggle}
              aria-label={dark ? 'Usar tema claro' : 'Usar tema escuro'}
              className="flex size-9 items-center justify-center rounded-md text-nav-muted hover:text-white"
            >
              {dark ? <Sun className="size-5 md:size-4" /> : <Moon className="size-5 md:size-4" />}
            </button>
          </TooltipTrigger>
          <TooltipContent>{dark ? 'Tema claro' : 'Tema escuro'}</TooltipContent>
        </Tooltip>
        <button
          type="button"
          onClick={() => setOpen(true)}
          aria-label="Buscar"
          className="flex size-9 items-center justify-center text-white md:w-[300px] md:justify-start md:gap-2 md:rounded-md md:border md:border-nav-border md:bg-nav-search md:px-3 md:text-sm md:text-nav-muted"
        >
          <Search className="size-5 md:size-4" />
          <span className="hidden flex-1 text-left md:block">Buscar time, jogador, edição…</span>
          <kbd className="hidden rounded-sm border border-nav-border px-1.5 font-mono text-xs md:block">⌘K</kbd>
        </button>
        </div>
      </div>
      <CommandDialog
        open={open}
        onOpenChange={(o) => {
          setOpen(o)
          if (!o) setQuery('')
        }}
      >
        <CommandInput placeholder="Buscar time, jogador, edição…" value={query} onValueChange={setQuery} />
        <CommandList>
          <CommandEmpty>{searchingPlayers ? 'Buscando…' : 'Nada encontrado.'}</CommandEmpty>
          {query.trim().length >= 2 && (teams.data?.length ?? 0) > 0 && (
            <CommandGroup heading="Times">
              {teams.data!.map((t) => (
                <CommandItem key={t.team_id} value={`time ${teamName(t)} ${t.name}`} onSelect={() => go(`/teams/${t.team_id}`)}>
                  <Flag code={t.country_code} w={20} h={14} />
                  {teamName(t)}
                </CommandItem>
              ))}
            </CommandGroup>
          )}
          {(players.data?.length ?? 0) > 0 && (
            <CommandGroup heading="Jogadores">
              {players.data!.map((p) => (
                <CommandItem
                  key={p.player_id}
                  value={`${debouncedQuery} jogador ${playerName(p)} ${p.player_id}`}
                  onSelect={() => go(`/players/${p.player_id}`)}
                >
                  {playerName(p)}
                </CommandItem>
              ))}
            </CommandGroup>
          )}
          {compList.map((c, idx) => {
            const title = competitionName(c.name)
            const seasons = seasonQueries[idx]?.data ?? []
            return (
              <CommandGroup key={c.competition_id} heading={title}>
                <CommandItem value={`${title} todas as edições`} onSelect={() => go(`/competitions/${c.competition_id}`)}>
                  Todas as edições
                </CommandItem>
                {seasons.map((s) => {
                  const year = seasonYear(s.start_date)
                  return (
                    <CommandItem
                      key={s.season_id}
                      value={`${title} edição ${year} ${s.name}`}
                      onSelect={() => go(`/seasons/${s.season_id}`)}
                    >
                      Edição {year}
                    </CommandItem>
                  )
                })}
              </CommandGroup>
            )
          })}
        </CommandList>
      </CommandDialog>
    </header>
  )
}
