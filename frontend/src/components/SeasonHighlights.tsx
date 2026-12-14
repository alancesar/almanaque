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
    <li className="flex flex-col gap-3 rounded-lg border border-border p-4">
      <span className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">{card.label}</span>
      <div className="flex items-center gap-3">
        <Flag code={card.team.country_code} />
        <div className="min-w-0 flex-1">
          <div className="truncate text-sm font-semibold">{card.name}</div>
          <div className="text-xs text-muted-foreground">{card.value}</div>
        </div>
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
      <ul className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 md:grid-cols-5">
        {cards.map((card) => <HighlightCard key={card.key} card={card} />)}
      </ul>
    </section>
  )
}
