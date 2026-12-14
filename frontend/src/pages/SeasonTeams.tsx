import { Link, useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { useSeasonTeams, useStandings } from '@/lib/api'
import { groupName, teamName } from '@/lib/format'

export default function SeasonTeams() {
  const seasonId = Number(useParams().seasonId)
  const teams = useSeasonTeams(seasonId)
  const standings = useStandings(seasonId)
  const groups = new Map((standings.data ?? []).map((g) => [g.group.group_id, g.group.name]))
  const list = teams.data ?? []

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-10">
        <SectionHeading title="Seleções" note={`${list.length} seleções`} />
        <div className="mt-6 grid grid-cols-4 gap-4">
          {list.map((t) => {
            const group = t.group_id ? groups.get(t.group_id) : undefined
            return (
              <Link
                key={t.team_id}
                to={`/seasons/${seasonId}/teams/${t.team_id}`}
                className="flex flex-col gap-4 rounded-lg border border-border p-5 hover:bg-muted/50"
              >
                <div className="flex items-start justify-between">
                  <Flag code={t.country_code} w={64} h={44} />
                  {t.champion && (
                    <span className="rounded-full bg-accent px-2 py-0.5 text-xs font-semibold text-accent-foreground">CAMPEÃ</span>
                  )}
                </div>
                <div>
                  <div className="font-display-title text-[22px] leading-none">{teamName(t)}</div>
                  <div className="mt-1 text-xs text-muted-foreground">
                    {t.display_name || t.association_code} · {t.confederation_code}
                  </div>
                </div>
                {group && t.played > 0 ? (
                  <div className="flex items-center justify-between border-t border-border pt-3 text-xs text-muted-foreground">
                    <span>{groupName(group)} · {t.position}º</span>
                    <span>
                      {t.won}V {t.drawn}E {t.lost}D · <b className="text-foreground">{t.points} pts</b>
                    </span>
                  </div>
                ) : t.played === 0 ? (
                  // Qualified, but no match of the edition has been played yet.
                  <div className="border-t border-border pt-3 text-xs text-muted-foreground">
                    {group ? `${groupName(group)} · ` : ''}
                    <b className="text-foreground">Classificada</b>
                  </div>
                ) : (
                  <div className="border-t border-border pt-3 text-xs text-muted-foreground">Sem fase de grupos</div>
                )}
              </Link>
            )
          })}
        </div>
        <p className="mt-6 text-xs text-muted-foreground">
          Técnico e retrospecto completo dependem de uma 2ª fonte (a FIFA não fornece).
        </p>
      </div>
    </main>
  )
}
