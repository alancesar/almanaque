import { useState } from 'react'
import { useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useTopScorers } from '@/lib/api'
import { fmtInt, teamName } from '@/lib/format'
import type { TopScorerEntry } from '@/lib/types'

const ALL = 'all'
const COLS = 'grid grid-cols-[32px_1fr_64px_64px_64px_64px_72px_72px] items-center gap-2'
const OTHER_CRITERIA = ['Assistências', 'Finalizações', 'Cartões', 'Defesas']

const playerName = (s: TopScorerEntry) => s.player.short_name || s.player.name

function Podium({ scorers }: { scorers: TopScorerEntry[] }) {
  return (
    <div className="grid grid-cols-3 gap-4">
      {scorers.map((s) => (
        <div key={s.player_id} className="flex flex-col gap-3 rounded-lg bg-foreground p-6 text-white">
          <div className="flex items-center justify-between">
            <span className="rounded-full bg-accent px-2 py-0.5 text-xs font-semibold text-accent-foreground">{s.rank}º</span>
            <Flag code={s.team.country_code} />
          </div>
          <div>
            <div className="font-display-title text-[28px] leading-none">{playerName(s)}</div>
            <div className="mt-1 text-xs text-nav-muted">{teamName(s.team)}</div>
          </div>
          <div className="flex items-end justify-between">
            <span className="font-display-title text-[64px] leading-none">{s.goals}</span>
            <span className="text-xs text-nav-muted">
              {s.assists} assist. · {s.penalty_goals} pên. · {s.matches_played} jogos
            </span>
          </div>
        </div>
      ))}
    </div>
  )
}

export default function SeasonTopScorers() {
  const seasonId = Number(useParams().seasonId)
  const scorers = useTopScorers(seasonId)
  const [teamId, setTeamId] = useState(ALL)
  const all = scorers.data ?? []

  const teams = [...new Map(all.map((s) => [s.team_id, s.team])).values()].sort((a, b) =>
    teamName(a).localeCompare(teamName(b), 'pt-BR'),
  )
  const filtered = teamId === ALL
  const podium = filtered ? all.slice(0, 3) : []
  const rows = filtered ? all.slice(3, 10) : all.filter((s) => String(s.team_id) === teamId)

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-8 flex items-center justify-between">
        <div className="flex gap-6 text-sm font-medium">
          <span className="border-b-2 border-foreground pb-1">Gols</span>
          {OTHER_CRITERIA.map((c) => (
            <span key={c} className="pb-1 text-muted-foreground/50" title="Sem dados ingeridos">{c}</span>
          ))}
        </div>
        <Select value={teamId} onValueChange={setTeamId}>
          <SelectTrigger className="h-10 w-[200px]">
            <SelectValue placeholder="Seleção" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>Todas as seleções</SelectItem>
            {teams.map((t) => (
              <SelectItem key={t.team_id} value={String(t.team_id)}>{teamName(t)}</SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="page-x mt-8">
        {podium.length > 0 && <Podium scorers={podium} />}
        <div className={podium.length > 0 ? 'mt-10' : ''}>
          <SectionHeading title="Artilharia" note={`${all.length} jogadores`} />
          <div className={`${COLS} border-b border-border py-3 text-xs font-semibold text-muted-foreground`}>
            <span>#</span>
            <span>Jogador</span>
            {['Jogos', 'Min.', 'Fin.', 'No alvo', 'Assist.', 'Gols'].map((h) => (
              <span key={h} className="text-center">{h}</span>
            ))}
          </div>
          {rows.map((s) => (
            <div key={s.player_id} className={`${COLS} h-14 border-b border-border text-sm`}>
              <span className="text-muted-foreground">{s.rank}</span>
              <span className="flex items-center gap-3">
                <Flag code={s.team.country_code} />
                <span>
                  <span className="block font-semibold">{playerName(s)}</span>
                  <span className="block text-xs text-muted-foreground">{teamName(s.team)}</span>
                </span>
              </span>
              {[s.matches_played, fmtInt(s.minutes_played), s.attempts, s.attempts_on_target, s.assists].map((v, i) => (
                <span key={i} className="text-center text-muted-foreground">{v}</span>
              ))}
              <span className="text-center font-display text-xl font-extrabold">{s.goals}</span>
            </div>
          ))}
        </div>
      </div>
    </main>
  )
}
