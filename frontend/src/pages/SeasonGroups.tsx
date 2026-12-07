import { Link, useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { useStandings } from '@/lib/api'
import { groupName, teamName } from '@/lib/format'

const COLS = 'grid grid-cols-[1fr_repeat(7,32px)_44px] items-center'

export default function SeasonGroups() {
  const seasonId = Number(useParams().seasonId)
  const standings = useStandings(seasonId)
  const groups = [...(standings.data ?? [])].sort((a, b) => a.group.order - b.group.order)

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-6 flex items-center gap-6 text-xs text-muted-foreground">
        <span className="flex items-center gap-2"><span className="h-3 w-[3px] bg-success" /> Classificado às oitavas</span>
        <span>J jogos · V vitórias · E empates · D derrotas · GP gols pró · GC gols contra · SG saldo</span>
      </div>
      <div className="page-x mt-6 grid grid-cols-2 gap-x-16 gap-y-10">
        {groups.map(({ group, entries }) => (
          <section key={group.group_id}>
            <div className={`${COLS} border-b-2 border-foreground pb-2`}>
              <h2 className="font-display-title text-2xl leading-none">{groupName(group.name)}</h2>
              {['J', 'V', 'E', 'D', 'GP', 'GC', 'SG', 'PTS'].map((h) => (
                <span key={h} className="text-center text-xs font-semibold text-muted-foreground">{h}</span>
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
                  <span key={i} className="text-center text-muted-foreground">{v}</span>
                ))}
                <span className="text-center font-display text-xl font-extrabold">{e.points}</span>
              </div>
            ))}
          </section>
        ))}
      </div>
    </main>
  )
}
