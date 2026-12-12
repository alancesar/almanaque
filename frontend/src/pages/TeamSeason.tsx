import { useQueries } from '@tanstack/react-query'
import { useParams } from 'react-router-dom'
import { ChampionPath, pathResult } from '@/components/ChampionPath'
import { Crumbs } from '@/components/Crumbs'
import { editionTitle, useEdition } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { useMatches, useSquad, useTeam } from '@/lib/api'
import { competitionName, groupName, isUpcoming, SHOOTOUT, teamName } from '@/lib/format'
import type { MatchDetails } from '@/lib/types'

const POSITIONS_M: [number, string][] = [[0, 'Goleiros'], [1, 'Defensores'], [2, 'Meio-campistas'], [3, 'Atacantes']]
const POSITIONS_F: [number, string][] = [[0, 'Goleiras'], [1, 'Defensoras'], [2, 'Meio-campistas'], [3, 'Atacantes']]

export default function TeamSeason() {
  const { seasonId: sid, teamId: tid } = useParams()
  const seasonId = Number(sid)
  const teamId = Number(tid)
  const team = useTeam(teamId)
  const squad = useSquad(teamId, seasonId)
  const matches = useMatches(seasonId, teamId)
  const { competition, season } = useEdition(seasonId)
  const list = [...(matches.data ?? [])].sort((a, b) => a.date.localeCompare(b.date))
  // Matches still to be played have no result, goals or team sheets yet.
  const played = list.filter((m) => !isUpcoming(m))

  const details = useQueries({
    queries: played.map((m) => ({
      queryKey: ['details', m.match_id],
      queryFn: async () => {
        const res = await fetch(`/api/matches/${m.match_id}/details`)
        if (!res.ok) throw new Error(String(res.status))
        return (await res.json()) as MatchDetails
      },
    })),
  })

  const goalsBy = new Map<number, number>()
  details.forEach((q) => {
    const d = q.data
    if (!d) return
    const sheet = d.home_team.team_id === teamId ? d.home_team : d.away_team
    for (const g of sheet.goals) {
      if (g.period === SHOOTOUT || g.type === 3) continue
      goalsBy.set(g.player_id, (goalsBy.get(g.player_id) ?? 0) + 1)
    }
  })
  const lastDetails = details[details.length - 1]?.data
  const lastSheet = lastDetails && (lastDetails.home_team.team_id === teamId ? lastDetails.home_team : lastDetails.away_team)
  const starters = new Set(lastSheet?.players.filter((p) => p.status === 1).map((p) => p.player_id))
  const captain = lastSheet?.players.find((p) => p.captain)?.player_id

  let w = 0, d = 0, l = 0, gf = 0, ga = 0
  for (const m of played) {
    const r = pathResult(m, teamId)
    if (r === 'V') w++
    else if (r === 'E') d++
    else l++
    const home = m.home_team.team_id === teamId
    gf += home ? m.regular_score.home : m.regular_score.away
    ga += home ? m.regular_score.away : m.regular_score.home
  }

  const t = team.data
  const isFemale = t?.gender === 2 || competition?.gender === 2
  const positions = isFemale ? POSITIONS_F : POSITIONS_M
  const final = list.find((m) => m.stage.name === 'Final')
  const champion = season?.champion?.team_id === teamId
  const group = list.find((m) => m.group)?.group
  const players = squad.data?.players ?? []

  const stat = (v: number | string, label: string) => (
    <div>
      <div className="font-display-title text-[40px] leading-none">{v}</div>
      <div className="text-xs text-muted-foreground">{label}</div>
    </div>
  )

  return (
    <main className="page-x pb-16">
      <div className="pt-6">
        <Crumbs
          items={[
            {
              label: competition ? competitionName(competition.name) : '…',
              to: competition ? `/competitions/${competition.competition_id}` : '/',
            },
            { label: season ? editionTitle(season) : '…', to: `/seasons/${seasonId}` },
            { label: 'Times' },
            { label: teamName(t) },
          ]}
        />
      </div>
      <div className="flex items-end justify-between border-b border-border pb-6 pt-6">
        <div className="flex items-end gap-6">
          {t && <Flag code={t.country_code} w={96} h={64} />}
          <div>
            <p className="mb-1 flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {champion && <span className="rounded-full bg-accent px-2 py-0.5 text-accent-foreground">Campeã</span>}
              {t?.confederation_code}{group ? ` · ${groupName(group.name)}` : ''}
            </p>
            <h1 className="font-display-title text-[88px] leading-[80px]">{teamName(t)}</h1>
          </div>
        </div>
        <div className="flex gap-10">
          {stat(list.length, 'jogos')}
          {stat(`${w}-${d}-${l}`, 'V-E-D')}
          {stat(gf, 'gols pró')}
          {stat(ga, 'gols contra')}
        </div>
      </div>

      <div className="mt-10 flex gap-12">
        <section className="w-[836px]">
          <div className="flex items-baseline justify-between border-b-2 border-foreground pb-3">
            <h2 className="font-display-title text-2xl leading-none">Elenco</h2>
            <span className="text-sm text-muted-foreground">
              {players.length} {isFemale ? 'jogadoras' : 'jogadores'} · em negrito, titulares {final ? 'na final' : 'no último jogo'}
            </span>
          </div>
          <div className="mt-4 grid grid-cols-2 gap-x-12 gap-y-6">
            {positions.map(([pos, label]) => {
              const rows = players.filter((p) => p.position === pos).sort((a, b) => (a.jersey_num ?? 99) - (b.jersey_num ?? 99))
              return (
                <div key={pos}>
                  <div className="flex justify-between border-b border-border pb-1 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                    <span>{label}</span>
                    <span>Gols</span>
                  </div>
                  {rows.map((p) => (
                    <div key={p.player_id} className={`flex h-9 items-center gap-3 border-b border-border text-sm ${starters.has(p.player_id) ? 'font-semibold' : ''}`}>
                      <span className="w-6 text-muted-foreground">{p.jersey_num ?? ''}</span>
                      <span className="flex-1">{p.short_name || p.name}{p.player_id === captain && <span className="ml-2 text-xs text-muted-foreground">C</span>}</span>
                      <span>{goalsBy.get(p.player_id) ?? '–'}</span>
                    </div>
                  ))}
                </div>
              )
            })}
          </div>
        </section>
        <div className="flex-1">
          <ChampionPath title="Campanha" teamId={teamId} matches={list} />
        </div>
      </div>
    </main>
  )
}
