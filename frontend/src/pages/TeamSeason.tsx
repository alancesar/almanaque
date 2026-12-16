import { useParams } from 'react-router-dom'
import { ChampionPath, pathResult } from '@/components/ChampionPath'
import { Crumbs } from '@/components/Crumbs'
import { editionTitle, useEdition } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { TeamCoaches } from '@/components/TeamCoaches'
import { TeamProfile } from '@/components/TeamProfile'
import { useCoaches, useMatches, useSquad, useTeam } from '@/lib/api'
import { competitionName, groupName, headCoach, isUpcoming, teamName, titleCase } from '@/lib/format'

const POSITIONS_M: [number, string][] = [[0, 'Goleiros'], [1, 'Defensores'], [2, 'Meio-campistas'], [3, 'Atacantes']]
const POSITIONS_F: [number, string][] = [[0, 'Goleiras'], [1, 'Defensoras'], [2, 'Meio-campistas'], [3, 'Atacantes']]

export default function TeamSeason() {
  const { seasonId: sid, teamId: tid } = useParams()
  const seasonId = Number(sid)
  const teamId = Number(tid)
  const team = useTeam(teamId)
  const squad = useSquad(teamId, seasonId)
  const coaches = useCoaches(teamId, seasonId)
  const head = headCoach(coaches.data ?? [])
  const matches = useMatches(seasonId, teamId)
  const { competition, season } = useEdition(seasonId)
  const list = [...(matches.data ?? [])].sort((a, b) => a.date.localeCompare(b.date))
  // Matches still to be played have no result, goals or team sheets yet.
  const played = list.filter((m) => !isUpcoming(m))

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
    <div className="min-w-0">
      <div className="font-display-title text-[32px] leading-none md:text-[40px]">{v}</div>
      <div className="mt-1 text-xs text-muted-foreground md:mt-0">{label}</div>
    </div>
  )

  return (
    <main className="page-x pb-16">
      <div className="pt-5 md:pt-6">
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
      <div className="flex flex-col items-start gap-6 border-b border-border pb-6 pt-5 md:pt-6 lg:flex-row lg:items-end lg:justify-between">
        <div className="flex w-full min-w-0 items-end gap-6 lg:flex-1">
          {t && <Flag code={t.country_code} w={96} h={64} className="hidden md:block" />}
          <div className="min-w-0 flex-1">
            <div className="mb-2 flex items-center gap-3 md:mb-1 md:gap-2">
              {t && <Flag code={t.country_code} w={44} h={30} className="md:hidden" />}
              <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                {champion && <span className="rounded-full bg-accent px-2 py-0.5 text-accent-foreground">Campeã</span>}
                <span>
                  {t?.confederation_code}{group ? ` · ${groupName(group.name)}` : ''}
                </span>
              </p>
            </div>
            <h1 className="font-display-title min-w-0 break-words text-[52px] leading-[48px] md:text-[88px] md:leading-[80px]">
              {teamName(t)}
            </h1>
            {head && (
              <p className="mt-2 flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5">
                <span className="font-mono text-xs uppercase tracking-[0.08em] text-muted-foreground">Técnico</span>
                <span className="text-base font-semibold">{titleCase(head.name)}</span>
              </p>
            )}
          </div>
        </div>
        <div className="grid w-full grid-cols-2 gap-x-8 gap-y-4 sm:grid-cols-4 lg:flex lg:w-auto lg:shrink-0 lg:gap-10">
          {stat(list.length, 'jogos')}
          {stat(`${w}-${d}-${l}`, 'V-E-D')}
          {stat(gf, 'gols pró')}
          {stat(ga, 'gols contra')}
        </div>
      </div>

      <div className="mt-8 flex flex-col gap-10 md:mt-10 lg:flex-row lg:gap-12">
        <section className="w-full min-w-0 lg:flex-1 xl:w-[836px] xl:flex-none">
          <div className="flex flex-col gap-1 border-b-2 border-foreground pb-3 sm:flex-row sm:items-baseline sm:justify-between sm:gap-4">
            <h2 className="font-display-title text-2xl leading-none">Elenco</h2>
            <span className="text-sm text-muted-foreground">
              {players.length} {isFemale ? 'jogadoras' : 'jogadores'} · em negrito, titulares {final ? 'na final' : 'no último jogo'}
            </span>
          </div>
          <div className="mt-4 grid grid-cols-1 gap-y-6 md:grid-cols-2 md:gap-x-12">
            {positions.map(([pos, label]) => {
              const rows = players.filter((p) => p.position === pos).sort((a, b) => (a.jersey_num ?? 99) - (b.jersey_num ?? 99))
              return (
                <div key={pos} className="min-w-0">
                  <div className="flex justify-between border-b border-border pb-1 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                    <span>{label}</span>
                    <span>Gols</span>
                  </div>
                  {rows.map((p) => (
                    <div key={p.player_id} className={`flex h-9 items-center gap-3 border-b border-border text-sm ${p.started ? 'font-semibold' : ''}`}>
                      <span className="w-6 shrink-0 text-muted-foreground">{p.jersey_num ?? ''}</span>
                      <span className="flex min-w-0 flex-1 items-baseline gap-2">
                        <span className="min-w-0 truncate">{p.short_name || p.name}</span>
                        {p.captain && <span className="shrink-0 text-xs text-muted-foreground">C</span>}
                      </span>
                      <span className="shrink-0">{p.goals || '–'}</span>
                    </div>
                  ))}
                </div>
              )
            })}
          </div>
        </section>
        <div className="flex w-full min-w-0 flex-col gap-10 lg:w-[340px] lg:shrink-0 lg:gap-12 xl:w-[396px]">
          <ChampionPath title="Campanha" teamId={teamId} matches={list} />
          <TeamProfile seasonId={seasonId} teamId={teamId} />
          <TeamCoaches coaches={coaches.data ?? []} />
        </div>
      </div>
    </main>
  )
}
