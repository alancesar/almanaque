import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { usePowerRanking } from '@/lib/api'
import { fmtDec, teamName } from '@/lib/format'
import type { PowerRankingCategory } from '@/lib/types'

const CATEGORIES: { key: PowerRankingCategory; label: string }[] = [
  { key: 'attacking', label: 'Ataque' },
  { key: 'defensive', label: 'Defesa' },
  { key: 'creativity', label: 'Criatividade' },
  { key: 'in_possession', label: 'Com a bola' },
  { key: 'defending_the_goal', label: 'Goleiros' },
]

function Move({ change }: { change?: number }) {
  if (!change) return <span className="w-8 text-center text-xs text-muted-foreground">–</span>
  return (
    <span className={`w-8 text-center text-xs font-semibold ${change > 0 ? 'text-success' : 'text-destructive'}`}>
      {change > 0 ? '▲' : '▼'} {Math.abs(change)}
    </span>
  )
}

// FIFA's power ranking exists for the 2026 World Cup only: the block renders nothing for an edition
// whose first category (the one asked for first) comes back empty.
export function SeasonPowerRanking({ seasonId }: { seasonId: number }) {
  const [category, setCategory] = useState<PowerRankingCategory>('attacking')
  const ranking = usePowerRanking(seasonId, category)
  const first = usePowerRanking(seasonId, 'attacking')

  if (!first.data || first.data.entries.length === 0) return null

  const entries = ranking.data?.entries ?? []

  return (
    <section className="page-x mt-10 md:mt-12">
      <SectionHeading title="Power ranking" note="Os 10 melhores segundo a FIFA" />
      <Tabs value={category} onValueChange={(v) => setCategory(v as PowerRankingCategory)} className="mt-4">
        <div className="overflow-x-auto">
          <TabsList>
            {CATEGORIES.map((c) => <TabsTrigger key={c.key} value={c.key}>{c.label}</TabsTrigger>)}
          </TabsList>
        </div>
      </Tabs>
      <ol className="mt-2" aria-busy={ranking.isPlaceholderData}>
        {entries.map((e) => (
          <li key={e.player.player_id} className="flex h-14 items-center gap-3 border-b border-border">
            <span className="w-5 text-sm text-muted-foreground">{e.rank}</span>
            <Flag code={e.team.country_code} />
            <Link to={`/players/${e.player.player_id}`} className="group/player min-w-0 flex-1">
              <div className="truncate text-sm font-semibold group-hover/player:underline">{e.player.short_name || e.player.name}</div>
              <div className="text-xs text-muted-foreground">{teamName(e.team)}</div>
            </Link>
            <Move change={e.rank_change} />
            <span className="w-12 text-right font-display text-2xl font-extrabold">{fmtDec(e.score, 1)}</span>
          </li>
        ))}
      </ol>
    </section>
  )
}
