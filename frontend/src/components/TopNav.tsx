import { useEffect, useState } from 'react'
import { Link, NavLink, useNavigate } from 'react-router-dom'
import { Search } from 'lucide-react'
import { CommandDialog, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command'
import { useCompetitions, useCompetitionSeasons } from '@/lib/api'
import { competitionName, seasonYear } from '@/lib/format'

export function TopNav() {
  const [open, setOpen] = useState(false)
  const navigate = useNavigate()
  const competitions = useCompetitions()
  const compList = competitions.data ?? []
  const seasonQueries = useCompetitionSeasons(
    compList.map((c) => c.competition_id),
    open,
  )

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
    navigate(to)
  }

  return (
    <header className="bg-foreground text-white">
      <div className="page-x flex h-16 items-center justify-between">
        <Link to="/" className="flex items-center gap-2.5">
          <span className="size-[22px] rounded-[3px] bg-accent" />
          <span className="font-display-title text-[26px] leading-none tracking-[0.02em]">Súmula</span>
        </Link>
        <nav className="flex items-center gap-8 text-sm font-medium">
          <NavLink to="/" end className={({ isActive }) => (isActive ? 'text-white' : 'text-nav-muted hover:text-white')}>
            Competições
          </NavLink>
          <span className="text-nav-muted">Edições</span>
          <span className="text-nav-muted">Times</span>
          <span className="text-nav-muted">Jogadores</span>
        </nav>
        <button
          type="button"
          onClick={() => setOpen(true)}
          className="flex h-9 w-[300px] items-center gap-2 rounded-md border border-nav-border bg-nav-search px-3 text-sm text-nav-muted"
        >
          <Search className="size-4" />
          <span className="flex-1 text-left">Buscar time, jogador, edição…</span>
          <kbd className="rounded-sm border border-nav-border px-1.5 font-mono text-xs">⌘K</kbd>
        </button>
      </div>
      <CommandDialog open={open} onOpenChange={setOpen}>
        <CommandInput placeholder="Buscar edição…" />
        <CommandList>
          <CommandEmpty>Nada encontrado.</CommandEmpty>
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
