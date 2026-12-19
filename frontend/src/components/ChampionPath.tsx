import { Ved } from './Ved'
import { SectionHeading } from './SectionHeading'
import { groupName, isUpcoming, sideLabel, stageShort, winnerOf } from '@/lib/format'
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
          const upcoming = isUpcoming(m)
          const mine = home ? m.regular_score.home : m.regular_score.away
          const theirs = home ? m.regular_score.away : m.regular_score.home
          const pen = m.penalty_shootout_score
          const penText = pen ? ` (${home ? pen.home : pen.away}–${home ? pen.away : pen.home})` : ''
          return (
            <li key={m.match_id} className="flex h-11 items-center gap-3 border-b border-border text-sm">
              {upcoming ? <span className="w-6 shrink-0" /> : <Ved result={pathResult(m, teamId)} />}
              <span className="w-[72px] shrink-0 truncate text-xs text-muted-foreground">
                {m.group ? groupName(m.group.name) : stageShort(m.stage)}
              </span>
              <span className="min-w-0 flex-1 truncate font-medium">{sideLabel(m, home ? 'away' : 'home')}</span>
              <span className="shrink-0 whitespace-nowrap font-display text-lg font-extrabold">
                {upcoming ? '—' : `${mine}–${theirs}`}
                <span className="text-sm text-muted-foreground">{upcoming ? '' : penText}</span>
              </span>
            </li>
          )
        })}
      </ul>
    </section>
  )
}
