import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { usePlayerSearch, useAwards, WORLD_CUP_ID } from '@/lib/api'
import { AWARDS, MAIN_AWARDS, awardLabel, playerName, teamName } from '@/lib/format'
import type { AwardEntry } from '@/lib/types'

const MOST_AWARDED = 12

type Laureate = { playerId: number; entry: AwardEntry; awards: AwardEntry[] }

// Players ranked by how many main awards they won, keeping only the repeat winners.
function mostAwarded(entries: AwardEntry[]): Laureate[] {
  const byPlayer = new Map<number, Laureate>()
  for (const e of entries) {
    const l = byPlayer.get(e.player_id) ?? { playerId: e.player_id, entry: e, awards: [] }
    l.awards.push(e)
    byPlayer.set(e.player_id, l)
  }
  return [...byPlayer.values()]
    .filter((l) => l.awards.length > 1)
    .sort((a, b) => b.awards.length - a.awards.length || b.entry.year - a.entry.year)
    .slice(0, MOST_AWARDED)
}

function SearchResults({ query }: { query: string }) {
  const results = usePlayerSearch(query)

  if (results.isLoading) return <Skeleton className="h-40 w-full" />
  if (!results.data?.length) return <p className="py-10 text-center text-sm text-muted-foreground">Nenhum jogador encontrado.</p>

  return (
    <ul className="divide-y divide-border rounded-[10px] border border-border">
      {results.data.map((p) => (
        <li key={p.player_id}>
          <Link to={`/players/${p.player_id}`} className="block px-4 py-3 text-sm font-medium hover:bg-muted/50">
            {playerName(p)}
          </Link>
        </li>
      ))}
    </ul>
  )
}

function Laureates({ list }: { list: Laureate[] }) {
  if (list.length === 0) return null

  return (
    <section className="flex flex-col gap-4">
      <h2 className="font-display-title text-[32px] leading-none md:text-[40px]">Mais premiados</h2>
      <div className="grid grid-cols-1 gap-3 md:grid-cols-2 md:gap-4 xl:grid-cols-3">
        {list.map((l) => (
          <Link
            key={l.playerId}
            to={`/players/${l.playerId}`}
            className="flex items-center gap-3.5 rounded-[10px] border border-border p-4 transition-colors hover:bg-muted/50"
          >
            <Flag code={l.entry.team.country_code} w={40} h={27} />
            <div className="min-w-0 flex-1">
              <div className="truncate text-base font-semibold">{playerName(l.entry.player)}</div>
              <div className="mt-0.5 text-xs text-muted-foreground">
                {l.awards.map((a) => `${awardLabel(a.kind)} ${a.year}`).join(' · ')}
              </div>
            </div>
            <span className="rounded-full bg-accent px-2 py-0.5 text-xs font-semibold text-accent-foreground">
              {l.awards.length}×
            </span>
          </Link>
        ))}
      </div>
    </section>
  )
}

function WinnersByAward({ entries }: { entries: AwardEntry[] }) {
  const [kind, setKind] = useState(MAIN_AWARDS[0])
  const rows = entries.filter((e) => e.kind === kind)

  return (
    <section className="flex flex-col gap-4">
      <h2 className="font-display-title text-[32px] leading-none md:text-[40px]">Vencedores por prêmio</h2>
      <div className="-mx-4 overflow-x-auto px-4 md:mx-0 md:px-0">
        <ToggleGroup
          type="single"
          variant="pill"
          size="sm"
          spacing={2}
          value={String(kind)}
          onValueChange={(v) => v && setKind(Number(v))}
          aria-label="Prêmio"
        >
          {MAIN_AWARDS.map((k) => (
            <ToggleGroupItem key={k} value={String(k)}>
              {AWARDS[k].short}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
      </div>
      {kind === 8 && (
        <p className="text-xs text-muted-foreground">A FIFA não publicou o Melhor Jovem de 2022 e 2026.</p>
      )}
      <ul className="divide-y divide-border rounded-[10px] border border-border">
        {rows.map((e) => (
          <li key={`${e.season_id}-${e.player_id}`}>
            <Link
              to={`/players/${e.player_id}`}
              className="flex items-center gap-3 px-4 py-3 transition-colors hover:bg-muted/50"
            >
              <span className="w-12 font-mono text-sm text-muted-foreground">{e.year}</span>
              <Flag code={e.team.country_code} w={28} h={19} />
              <span className="min-w-0 flex-1 truncate text-sm font-semibold">{playerName(e.player)}</span>
              <span className="hidden text-xs text-muted-foreground md:inline">{teamName(e.team)}</span>
            </Link>
          </li>
        ))}
        {rows.length === 0 && <li className="px-4 py-6 text-center text-sm text-muted-foreground">Sem vencedores.</li>}
      </ul>
    </section>
  )
}

export default function Players() {
  const awards = useAwards()
  const [query, setQuery] = useState('')

  const worldCup = useMemo(
    () => (awards.data ?? []).filter((a) => a.competition_id === WORLD_CUP_ID && MAIN_AWARDS.includes(a.kind)),
    [awards.data],
  )
  const laureates = useMemo(() => mostAwarded(worldCup), [worldCup])
  const searching = query.trim().length >= 2

  return (
    <main className="pb-16">
      <div className="page-x border-b border-border pb-4 pt-6 md:pb-10 md:pt-10">
        <Crumbs items={[{ label: 'Início', to: '/' }, { label: 'Jogadores' }]} />
        <div className="flex items-end justify-between pt-4 md:pt-5">
          <h1 className="font-display-title text-[56px] leading-[52px] md:text-[96px] md:leading-[88px]">Jogadores</h1>
          <span className="hidden text-sm text-muted-foreground md:block">Copa do Mundo FIFA · prêmios individuais</span>
        </div>
      </div>

      <div className="page-x mt-4 flex flex-col gap-8 md:mt-8 md:gap-12">
        <Input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Buscar jogador pelo nome…"
          aria-label="Buscar jogador"
          className="h-11 px-3.5 text-sm md:max-w-md"
        />

        {searching ? (
          <SearchResults query={query} />
        ) : awards.isLoading ? (
          <Skeleton className="h-64 w-full" />
        ) : (
          <>
            <Laureates list={laureates} />
            <WinnersByAward entries={worldCup} />
          </>
        )}
      </div>
    </main>
  )
}
