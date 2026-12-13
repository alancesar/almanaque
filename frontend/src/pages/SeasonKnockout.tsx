import { Link, useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { useMatches } from '@/lib/api'
import { fmtDayMonth, isThirdPlace, isUpcoming, sideLabel, stageName, winnerOf } from '@/lib/format'
import type { MatchEntry } from '@/lib/types'

// Order each round so the matches feeding the same next-round match sit next
// to each other. Feeders are found through the "W49"-style placeholders.
function orderRounds(rounds: MatchEntry[][]): MatchEntry[][] {
  const out = rounds.map((r) => [...r].sort((a, b) => a.match_number - b.match_number))
  for (let i = out.length - 2; i >= 0; i--) {
    const byNumber = new Map(out[i].map((m) => [m.match_number, m]))
    const placed: MatchEntry[] = []
    for (const next of out[i + 1]) {
      for (const ph of [next.place_holder_home, next.place_holder_away]) {
        const n = Number(ph?.replace(/\D/g, ''))
        const f = byNumber.get(n)
        if (f && !placed.includes(f)) placed.push(f)
      }
    }
    out[i] = [...placed, ...out[i].filter((m) => !placed.includes(m))]
  }
  return out
}

function TeamLine({ m, side }: { m: MatchEntry; side: 'home' | 'away' }) {
  const t = m[side]
  const score = m.regular_score[side]
  const pen = m.penalty_shootout_score?.[side]
  const w = winnerOf(m)
  const win = w === null || w === t.team_id
  return (
    <div className={`flex h-9 items-center gap-2 px-3 text-sm ${win ? 'font-semibold' : 'text-muted-foreground'}`}>
      <Flag code={t.country_code} w={20} h={14} />
      <span className="flex-1 truncate">{sideLabel(m, side)}</span>
      <span className="font-display text-lg font-extrabold">{isUpcoming(m) ? '' : score}{pen !== undefined && <span className="text-sm"> ({pen})</span>}</span>
    </div>
  )
}

function MatchCard({ m }: { m: MatchEntry }) {
  return (
    <Link to={`/matches/${m.match_id}`} className="block w-[284px] divide-y divide-border rounded-lg border border-border bg-card">
      <TeamLine m={m} side="home" />
      <TeamLine m={m} side="away" />
    </Link>
  )
}

export default function SeasonKnockout() {
  const seasonId = Number(useParams().seasonId)
  const matches = useMatches(seasonId)
  const ko = (matches.data ?? []).filter((m) => m.stage.type === 0)
  const stageMap = new Map(ko.map((m) => [m.stage_id, m.stage]))
  const stages = [...stageMap.values()].sort((a, b) => a.order - b.order)
  const isThird = isThirdPlace
  const roundStages = stages.filter((s) => !isThird(s))
  const third = ko.find((m) => isThird(m.stage))
  const rounds = orderRounds(roundStages.map((s) => ko.filter((m) => m.stage_id === s.stage_id)))
  const final = rounds[rounds.length - 1]?.[0]

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      {matches.data && roundStages.length === 0 && (
        <p className="page-x mt-8 text-sm text-muted-foreground">Esta edição não teve fase de mata-mata.</p>
      )}
      <div className="page-x mt-8 overflow-x-auto">
        <div className="flex gap-6 pb-3">
          {roundStages.map((s) => (
            <div key={s.stage_id} className="w-[284px] shrink-0 border-b-2 border-foreground pb-2 text-xs font-semibold uppercase tracking-wide">
              {stageName(s)} <span className="text-muted-foreground">· {fmtDayMonth(s.start_date)}{s.start_date.slice(0, 10) !== s.end_date.slice(0, 10) ? `–${fmtDayMonth(s.end_date)}` : ''}</span>
            </div>
          ))}
        </div>
        <div className="flex gap-6" style={{ minHeight: 820 }}>
          {rounds.map((round, i) => {
            const isFinal = i === rounds.length - 1
            return (
              <div key={roundStages[i]?.stage_id ?? i} className={`flex w-[284px] shrink-0 flex-col gap-4 ${isFinal ? 'justify-center gap-8' : 'justify-around'}`}>
                {isFinal && final ? (
                  <>
                    <Link to={`/matches/${final.match_id}`} className="block w-[284px] rounded-lg bg-foreground p-4 text-white">
                      <p className="mb-3 text-xs font-semibold uppercase tracking-wide text-accent">Final · {final.stadium.name}</p>
                      {(['home', 'away'] as const).map((side) => (
                        <div key={side} className="flex items-center gap-2 py-1.5">
                          <Flag code={final[side].country_code} w={28} h={19} />
                          <span className="flex-1 font-display-title text-xl">{sideLabel(final, side)}</span>
                          <span className="font-display text-3xl font-extrabold">
                            {isUpcoming(final) ? '' : final.regular_score[side]}
                            {final.penalty_shootout_score && <span className="text-lg"> ({final.penalty_shootout_score[side]})</span>}
                          </span>
                        </div>
                      ))}
                      <p className="mt-3 text-sm font-medium">Ver súmula da final →</p>
                    </Link>
                    {third && (
                      <div>
                        <p className="mb-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Disputa de 3º lugar · {fmtDayMonth(third.local_date)}</p>
                        <MatchCard m={third} />
                      </div>
                    )}
                  </>
                ) : (
                  round.map((m) => <MatchCard key={m.match_id} m={m} />)
                )}
              </div>
            )
          })}
        </div>
      </div>
    </main>
  )
}
