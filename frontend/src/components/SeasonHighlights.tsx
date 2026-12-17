import type { ReactNode } from 'react'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { usePlayerRankings, useTeamRankings } from '@/lib/api'
import { fmtDec, teamName } from '@/lib/format'
import type { PlayerStatMetric, Team, TeamStatMetric } from '@/lib/types'

const TEAM_METRICS: TeamStatMetric[] = ['xg', 'distance', 'possession', 'goals-conceded']
const PLAYER_METRICS: PlayerStatMetric[] = ['top-speed']

const TEAM_CARDS: Record<TeamStatMetric, { label: string; format: (v: number) => string }> = {
  xg: { label: 'Maior xG', format: (v) => `${fmtDec(v)} por jogo` },
  distance: { label: 'Mais correu', format: (v) => `${fmtDec(v, 1)} km por jogo` },
  possession: { label: 'Maior posse de bola', format: (v) => `${fmtDec(v, 0)}% em média` },
  'goals-conceded': { label: 'Melhor defesa', format: (v) => `${fmtDec(v)} gols sofridos por jogo` },
}

type Card = { key: string; label: string; name: string; team: Team; value: string }

function HighlightCard({ card }: { card: Card }) {
  return (
    <li className="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-0.5 rounded-lg border border-border px-3.5 py-3 md:gap-y-3 md:p-4">
      <span className="col-start-2 row-start-1 text-[11px] font-semibold uppercase tracking-wide text-muted-foreground md:col-span-2 md:col-start-1 md:text-xs">
        {card.label}
      </span>
      <Flag code={card.team.country_code} className="col-start-1 row-span-2 row-start-1 md:row-span-1 md:row-start-2" />
      <div className="col-start-2 row-start-2 min-w-0">
        <div className="truncate text-sm font-semibold">{card.name}</div>
        <div className="truncate text-xs text-muted-foreground">{card.value}</div>
      </div>
    </li>
  )
}

// Leaders of the fdh-api season statistics. A card is hidden when the edition has no data for its
// metric, and the whole block when none has.
export function SeasonHighlights({ seasonId, note }: { seasonId: number; note?: ReactNode }) {
  const teams = useTeamRankings(seasonId, TEAM_METRICS)
  const players = usePlayerRankings(seasonId, PLAYER_METRICS)

  const cards: Card[] = []
  TEAM_METRICS.forEach((metric, i) => {
    const leader = teams[i].data?.entries[0]
    if (!leader) return
    const { label, format } = TEAM_CARDS[metric]
    cards.push({ key: metric, label, name: teamName(leader.team), team: leader.team, value: format(leader.value) })
  })
  const fastest = players[0].data?.entries[0]
  if (fastest) {
    cards.push({
      key: 'top-speed',
      label: 'Jogador mais rápido',
      name: fastest.player.short_name || fastest.player.name,
      team: fastest.team,
      value: `${fmtDec(fastest.value, 1)} km/h · ${teamName(fastest.team)}`,
    })
  }

  if (cards.length === 0) return null

  return (
    <section className="page-x mt-10 md:mt-12">
      <SectionHeading title="Destaques" note={note} />
      <ul className="mt-4 grid grid-cols-1 gap-2.5 md:grid-cols-5 md:gap-3">
        {cards.map((card) => <HighlightCard key={card.key} card={card} />)}
      </ul>
    </section>
  )
}
