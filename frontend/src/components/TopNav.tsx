import { useEffect, useState } from 'react'
import { Link, NavLink, useLocation, useNavigate } from 'react-router-dom'
import { Menu, Moon, Search, Sun, X } from 'lucide-react'
import { Dialog as DialogPrimitive } from 'radix-ui'
import { useTheme } from '@/lib/theme'
import { CommandDialog, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { Flag } from '@/components/Flag'
import { useCompetitions, useCompetitionSeasons, usePlayerSearch, useTeamSummaries } from '@/lib/api'
import { competitionName, playerName, seasonYear, teamName } from '@/lib/format'

const SEARCH_DEBOUNCE_MS = 250

const NAV_ITEMS = [
  { to: '/', label: 'Competições', end: true },
  { to: '/editions', label: 'Edições', end: false },
  { to: '/teams', label: 'Times', end: false },
  { to: '/players', label: 'Jogadores', end: false },
] as const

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
  const [menuOpen, setMenuOpen] = useState(false)
  const [query, setQuery] = useState('')
  const debouncedQuery = useDebounced(query, SEARCH_DEBOUNCE_MS)
  const { pathname } = useLocation()
  const [prevPathname, setPrevPathname] = useState(pathname)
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

  if (prevPathname !== pathname) {
    setPrevPathname(pathname)
    if (menuOpen) setMenuOpen(false)
  }

  useEffect(() => {
    if (typeof window.matchMedia !== 'function') return
    const mq = window.matchMedia('(min-width: 768px)')
    const onChange = (e: MediaQueryListEvent) => {
      if (e.matches) setMenuOpen(false)
    }
    mq.addEventListener('change', onChange)
    return () => mq.removeEventListener('change', onChange)
  }, [])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'k' && (e.metaKey || e.ctrlKey)) {
        e.preventDefault()
        setMenuOpen(false)
        setOpen((o) => !o)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  const go = (to: string) => {
    setOpen(false)
    setMenuOpen(false)
    setQuery('')
    navigate(to)
  }

  return (
    <header className="bg-ink text-white">
      <div className="page-x flex h-[52px] items-center justify-between md:h-16">
        <Link to="/" className="flex shrink-0 items-center gap-2.5">
          <span className="size-[22px] rounded-[3px] bg-accent" />
          <span className="font-display-title text-[26px] leading-none tracking-[0.02em]">Almanaque</span>
        </Link>
        <nav aria-label="Navegação principal" className="hidden items-center gap-8 text-sm font-medium md:flex">
          {NAV_ITEMS.map(({ to, label, end }) => (
            <NavLink
              key={to}
              to={to}
              end={end}
              className={({ isActive }) => (isActive ? 'text-white' : 'text-nav-muted hover:text-white')}
            >
              {label}
            </NavLink>
          ))}
        </nav>
        <div className="flex shrink-0 items-center gap-1 md:gap-3">
          <Tooltip>
            <TooltipTrigger asChild>
              <button
                type="button"
                onClick={toggle}
                aria-label={dark ? 'Usar tema claro' : 'Usar tema escuro'}
                className="flex size-11 items-center justify-center rounded-md text-nav-muted hover:bg-white/10 hover:text-white md:size-9 md:hover:bg-transparent"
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
            className="flex size-11 items-center justify-center rounded-md text-white hover:bg-white/10 md:h-9 md:w-[300px] md:justify-start md:gap-2 md:border md:border-nav-border md:bg-nav-search md:px-3 md:text-sm md:text-nav-muted md:hover:bg-nav-search"
          >
            <Search className="size-5 md:size-4" />
            <span className="hidden flex-1 text-left md:block">Buscar time, jogador, edição…</span>
            <kbd className="hidden rounded-sm border border-nav-border px-1.5 font-mono text-xs md:block">⌘K</kbd>
          </button>
          <DialogPrimitive.Root open={menuOpen} onOpenChange={setMenuOpen}>
            <DialogPrimitive.Trigger asChild>
              <button
                type="button"
                aria-label="Abrir menu"
                aria-expanded={menuOpen}
                className="flex size-11 items-center justify-center rounded-md text-white hover:bg-white/10 md:hidden"
              >
                <Menu className="size-5" />
              </button>
            </DialogPrimitive.Trigger>
            <DialogPrimitive.Portal>
              <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-black/60 md:hidden" />
              <DialogPrimitive.Content className="fixed inset-y-0 right-0 z-50 flex w-[min(280px,85vw)] flex-col border-l border-nav-border bg-ink text-white outline-none md:hidden">
                <DialogPrimitive.Title className="sr-only">Menu de navegação</DialogPrimitive.Title>
                <DialogPrimitive.Description className="sr-only">
                  Navegue pelas seções principais do Almanaque
                </DialogPrimitive.Description>
                <div className="flex h-[52px] items-center justify-between border-b border-nav-border pl-4 pr-2">
                  <span className="flex items-center gap-2.5">
                    <span className="size-[22px] rounded-[3px] bg-accent" />
                    <span className="font-display-title text-[26px] leading-none tracking-[0.02em]">Almanaque</span>
                  </span>
                  <DialogPrimitive.Close asChild>
                    <button
                      type="button"
                      aria-label="Fechar menu"
                      className="flex size-11 items-center justify-center rounded-md text-nav-muted hover:bg-white/10 hover:text-white"
                    >
                      <X className="size-5" />
                    </button>
                  </DialogPrimitive.Close>
                </div>
                <nav aria-label="Menu principal" className="flex flex-col gap-1 p-3">
                  {NAV_ITEMS.map(({ to, label, end }) => (
                    <NavLink
                      key={to}
                      to={to}
                      end={end}
                      onClick={() => setMenuOpen(false)}
                      className={({ isActive }) =>
                        `flex min-h-11 items-center rounded-md px-3 text-base font-medium transition-colors ${
                          isActive
                            ? 'bg-accent font-semibold text-accent-foreground'
                            : 'text-nav-muted hover:bg-white/10 hover:text-white'
                        }`
                      }
                    >
                      {label}
                    </NavLink>
                  ))}
                </nav>
              </DialogPrimitive.Content>
            </DialogPrimitive.Portal>
          </DialogPrimitive.Root>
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
