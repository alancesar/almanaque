import { Ved } from './Ved'
import { SectionHeading } from './SectionHeading'
import { groupName, stageShort, teamName, winnerOf } from '@/lib/format'
import type { MatchEntry } from '@/lib/types'

export function pathResult(m: MatchEntry, teamId: number): 'V' | 'E' | 'D' {
  const w = winnerOf(m)
  if (w === teamId) return 'V'
  if (w === null) return 'E'
  return 'D'
}

export function ChampionPath({ title, teamId, matches }: { title: string; teamId: number; matches: MatchEntry[] }) {
  const rows = [...matches].sort((a, b) => a.date.localeCompare(b.date))
  return (
    <section>
      <SectionHeading title={title} />
      <ul>
        {rows.map((m) => {
          const home = m.home_team.team_id === teamId
          const opp = home ? m.away : m.home
          const mine = home ? m.regular_score.home : m.regular_score.away
          const theirs = home ? m.regular_score.away : m.regular_score.home
          const pen = m.penalty_shootout_score
          const penText = pen ? ` (${home ? pen.home : pen.away}–${home ? pen.away : pen.home})` : ''
          const final = m.stage.name === 'Final'
          return (
            <li key={m.match_id} className="flex h-11 items-center gap-3 border-b border-border text-sm">
              <Ved k={final ? 'F' : pathResult(m, teamId)} />
              <span className="w-[72px] shrink-0 text-xs text-muted-foreground">
                {m.group ? groupName(m.group.name) : stageShort(m.stage)}
              </span>
              <span className="flex-1 truncate font-medium">{teamName(opp)}</span>
              <span className="font-display text-lg font-extrabold">
                {mine}–{theirs}
                <span className="text-sm text-muted-foreground">{penText}</span>
              </span>
            </li>
          )
        })}
      </ul>
    </section>
  )
}
