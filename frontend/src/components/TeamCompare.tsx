import { useState, type Ref } from 'react'
import { Flag } from '@/components/Flag'
import { TeamRadar } from '@/components/TeamRadar'
import { teamName } from '@/lib/format'
import { fmtMetric, metricLabel, metricOf, MIN_RADAR_AXES, RADAR_AXES, teamsCount } from '@/lib/teamProfile'
import type { TeamProfile } from '@/lib/types'

type Axes = typeof RADAR_AXES

// A team marked for the comparison, with the line style it has in the radar.
function TeamCard({ profile, side }: { profile: TeamProfile; side: 'a' | 'b' }) {
  return (
    <div className="flex items-center gap-4 rounded-lg border border-border p-4">
      <Flag code={profile.team.country_code} w={56} h={38} />
      <div className="min-w-0 flex-1">
        <div className="truncate font-display-title text-[22px] leading-none">{teamName(profile.team)}</div>
        <div className="mt-1 flex items-center gap-2 text-xs text-muted-foreground">
          {side === 'a' ? (
            <span aria-hidden className="h-0.5 w-6 shrink-0 bg-chart-1" />
          ) : (
            <span aria-hidden className="h-3 w-6 shrink-0 border-2 border-dashed border-foreground bg-chart-2/60" />
          )}
          Time {side === 'a' ? 'A' : 'B'}
        </div>
      </div>
    </div>
  )
}

// The side that is ahead on a metric: the lower rank. "=" when they tie.
function leader(a?: { rank: number }, b?: { rank: number }) {
  if (!a || !b || a.rank === b.rank) return '='
  return a.rank < b.rank ? 'A' : 'B'
}

// The numbers behind the radar, as text. Only the axes both teams have data for.
function CompareTable({ axes, a, b }: { axes: Axes; a: TeamProfile; b: TeamProfile }) {
  return (
    <div className="mt-3 overflow-x-auto">
      <table className="w-full text-left text-sm">
        <thead className="text-xs text-muted-foreground">
          <tr>
            <th className="py-1 pr-2 align-bottom font-semibold">Eixo</th>
            <th className="py-1 pl-2 text-right align-bottom font-semibold md:w-[150px]">{teamName(a.team)}</th>
            <th className="py-1 pl-2 text-right align-bottom font-semibold md:w-[150px]">{teamName(b.team)}</th>
            <th className="whitespace-nowrap py-1 pl-2 text-right align-bottom font-semibold md:w-16">À frente</th>
          </tr>
        </thead>
        <tbody>
          {axes.map((axis) => {
            const ma = metricOf(a, axis.key)
            const mb = metricOf(b, axis.key)
            return (
              <tr key={axis.key} className="border-t border-border">
                <th scope="row" className="py-1.5 pr-2 font-normal">{metricLabel(axis.key) ?? axis.label}</th>
                {[ma, mb].map((m, i) => (
                  <td key={i} className="whitespace-nowrap py-1.5 pl-2 text-right font-mono text-xs">
                    {m ? (
                      <>
                        {fmtMetric(m)}
                        <span className="block text-muted-foreground md:ml-1 md:inline">· Nº {m.rank}</span>
                      </>
                    ) : '–'}
                  </td>
                ))}
                <td className="whitespace-nowrap py-1.5 pl-2 text-right font-mono text-xs">{leader(ma, mb)}</td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

// The comparison of two teams: the two marked cards, the radar and the table with the same numbers. With
// fewer shared axes than a radar needs, the message takes the radar's place and the table stays.
export function TeamCompare({ axes, a, b, ref }: { axes: Axes; a: TeamProfile; b: TeamProfile; ref?: Ref<HTMLElement> }) {
  const [table, setTable] = useState(true)
  const hasRadar = axes.length >= MIN_RADAR_AXES

  return (
    <section id="compare" ref={ref} className="mt-6 scroll-mt-4 rounded-lg border border-border p-4 md:p-5" aria-label="Comparação entre duas seleções">
      <h3 className="font-display-title text-[28px] leading-tight break-words">{teamName(a.team)} × {teamName(b.team)}</h3>
      <p className="mt-2 text-xs text-muted-foreground">Posição entre {teamsCount(a)} seleções · 0 a 100 (100 = 1º lugar)</p>

      <div className="mt-4 grid gap-6 md:grid-cols-[302px_minmax(0,1fr)]">
        <div className="flex min-w-0 flex-col gap-3">
          <TeamCard profile={a} side="a" />
          <TeamCard profile={b} side="b" />
        </div>
        {hasRadar ? (
          <TeamRadar axes={axes} a={a} b={b} />
        ) : (
          <div role="status" className="flex flex-col justify-center rounded-lg bg-muted p-6 text-sm">
            <p className="font-semibold">Estes dois times têm menos de {MIN_RADAR_AXES} métricas em comum para o radar.</p>
            <p className="mt-1 text-xs text-muted-foreground">
              {axes.length} {axes.length === 1 ? 'eixo' : 'eixos'} em comum · os valores estão na tabela abaixo
            </p>
          </div>
        )}
      </div>

      {axes.length > 0 && (
        <div className="mt-4">
          <button
            type="button"
            aria-expanded={table}
            onClick={() => setTable((v) => !v)}
            className="inline-flex min-h-11 items-center text-sm font-semibold underline-offset-2 hover:underline focus-visible:outline-2 focus-visible:outline-foreground md:min-h-10"
          >
            {table ? 'Ocultar tabela' : 'Ver como tabela'}
          </button>
          {table && <CompareTable axes={axes} a={a} b={b} />}
        </div>
      )}
    </section>
  )
}
