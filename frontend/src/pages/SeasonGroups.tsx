import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useStandings, useThirdPlace } from '@/lib/api'
import { groupName, teamName } from '@/lib/format'

const COLS = 'grid grid-cols-[1fr_32px_40px_44px] items-center md:grid-cols-[1fr_repeat(7,32px)_44px]'
// Below md only J, SG and PTS are shown (indexes into the 8 stat columns).
const MOBILE_COLS = new Set([0, 6, 7])

const HEADERS: [string, string][] = [
  ['J', 'Jogos'],
  ['V', 'Vitórias'],
  ['E', 'Empates'],
  ['D', 'Derrotas'],
  ['GP', 'Gols pró'],
  ['GC', 'Gols contra'],
  ['SG', 'Saldo de gols'],
  ['PTS', 'Pontos'],
]

export default function SeasonGroups() {
  const seasonId = Number(useParams().seasonId)
  const standings = useStandings(seasonId)
  const thirds = useThirdPlace(seasonId).data ?? []
  const [selected, setSelected] = useState<number | null>(null)
  const groups = [...(standings.data ?? [])].sort((a, b) => a.group.order - b.group.order)

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-6 hidden items-center gap-6 text-xs text-muted-foreground md:flex">
        <span className="flex items-center gap-2"><span className="h-3 w-[3px] bg-success" /> Classificado às oitavas</span>
      </div>
      <div className="page-x mt-5 overflow-x-auto [scrollbar-width:none] md:hidden [&::-webkit-scrollbar]:hidden">
        <ToggleGroup
          type="single"
          variant="pill"
          size="sm"
          spacing={2}
          value={selected === null ? 'all' : String(selected)}
          onValueChange={(v) => v && setSelected(v === 'all' ? null : Number(v))}
          aria-label="Grupo"
        >
          <ToggleGroupItem value="all">Todos</ToggleGroupItem>
          {groups.map(({ group }) => (
            <ToggleGroupItem key={group.group_id} value={String(group.group_id)}>
              {groupName(group.name).replace(/^Grupo\s+/i, '')}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
      </div>
      <div className="page-x mt-6 grid grid-cols-1 gap-x-16 gap-y-10 md:grid-cols-2">
        {groups.map(({ group, entries }) => (
          <section key={group.group_id} className={selected !== null && selected !== group.group_id ? 'hidden md:block' : undefined}>
            <div className={`${COLS} border-b-2 border-foreground pb-2`}>
              <h2 className="font-display-title text-2xl leading-none">{groupName(group.name)}</h2>
              {HEADERS.map(([h, label], i) => (
                <span key={h} className={`text-center ${MOBILE_COLS.has(i) ? '' : 'hidden md:block'}`}>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <button type="button" aria-label={label} className="cursor-help text-xs font-semibold text-muted-foreground">{h}</button>
                    </TooltipTrigger>
                    <TooltipContent>{label}</TooltipContent>
                  </Tooltip>
                </span>
              ))}
            </div>
            {[...entries].sort((a, b) => a.position - b.position).map((e) => (
              <div
                key={e.team_id}
                className={`${COLS} h-12 border-b border-border border-l-[3px] pl-3 text-sm ${e.position <= 2 ? 'border-l-success' : 'border-l-transparent'}`}
              >
                <span className="flex items-center gap-3">
                  <span className="w-3 text-muted-foreground">{e.position}</span>
                  <Flag code={e.team.country_code} />
                  <Link to={`/seasons/${seasonId}/teams/${e.team_id}`} className="font-medium hover:underline">{teamName(e.team)}</Link>
                </span>
                {[e.played, e.won, e.drawn, e.lost, e.goals_for, e.goals_against, e.goal_difference > 0 ? `+${e.goal_difference}` : e.goal_difference].map((v, i) => (
                  <span key={i} className={`text-center text-muted-foreground ${MOBILE_COLS.has(i) ? '' : 'hidden md:block'}`}>{v}</span>
                ))}
                <span className="text-center font-display text-xl font-extrabold">{e.points}</span>
              </div>
            ))}
          </section>
        ))}
      </div>
      {thirds.length > 0 && (
        <section className="page-x mt-12">
          <div className={`${COLS} border-b-2 border-foreground pb-2`}>
            <h2 className="font-display-title text-2xl leading-none">Melhores terceiros</h2>
            {HEADERS.map(([h, label], i) => (
              <span key={h} className={`text-center ${MOBILE_COLS.has(i) ? '' : 'hidden md:block'}`}>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <button type="button" aria-label={label} className="cursor-help text-xs font-semibold text-muted-foreground">{h}</button>
                  </TooltipTrigger>
                  <TooltipContent>{label}</TooltipContent>
                </Tooltip>
              </span>
            ))}
          </div>
          {thirds.map((e) => (
            <div
              key={e.team_id}
              className={`${COLS} h-12 border-b border-border border-l-[3px] pl-3 text-sm ${e.qualification_status === 'ConfirmedQualified' ? 'border-l-success' : 'border-l-transparent'}`}
            >
              <span className="flex items-center gap-3">
                <span className="w-4 text-muted-foreground">{e.position}</span>
                <Flag code={e.team.country_code} />
                <Link to={`/seasons/${seasonId}/teams/${e.team_id}`} className="font-medium hover:underline">{teamName(e.team)}</Link>
                <span className="text-xs text-muted-foreground">{groupName(e.group.name)}</span>
              </span>
              {[e.played, e.won, e.drawn, e.lost, e.goals_for, e.goals_against, e.goal_difference > 0 ? `+${e.goal_difference}` : e.goal_difference].map((v, i) => (
                <span key={i} className={`text-center text-muted-foreground ${MOBILE_COLS.has(i) ? '' : 'hidden md:block'}`}>{v}</span>
              ))}
              <span className="text-center font-display text-xl font-extrabold">{e.points}</span>
            </div>
          ))}
          <p className="mt-3 text-xs text-muted-foreground">Os melhores terceiros colocados avançam às oitavas; a faixa verde marca os já classificados.</p>
        </section>
      )}
    </main>
  )
}
