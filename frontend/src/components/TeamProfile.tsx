import { useState } from 'react'
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '@/components/ui/accordion'
import { Skeleton } from '@/components/ui/skeleton'
import { useTeamProfiles } from '@/lib/api'
import { fmtMetric, metricLabel, percentile, PHASE_PREVIEW, PROFILE_GROUPS, shownMetrics, teamsCount } from '@/lib/teamProfile'
import type { TeamProfileGroup, TeamProfileMetric } from '@/lib/types'

// A group of up to this many rows opens with the block.
const OPEN_UP_TO = 6

function MetricRow({ m }: { m: TeamProfileMetric }) {
  const label = metricLabel(m.key) ?? m.key
  return (
    <li className="grid grid-cols-[minmax(0,1fr)_4rem] gap-x-2 gap-y-1.5 border-b border-border py-2 text-sm md:flex md:h-10 md:items-center md:gap-3 md:py-0">
      <span className="min-w-0 truncate md:flex-1" title={label}>{label}</span>
      <span className="text-right font-mono text-xs md:w-16 md:shrink-0">{fmtMetric(m)}</span>
      <span className="col-span-2 flex items-center gap-2 md:contents">
        {/* The bar only repeats the rank, which is the text: it is decoration. */}
        <span aria-hidden className="h-1.5 flex-1 rounded-full bg-muted md:w-20 md:flex-none md:shrink-0">
          <span className="block h-full rounded-full bg-foreground" style={{ width: `${percentile(m.rank, m.of)}%` }} />
        </span>
        <span className="w-16 shrink-0 text-right font-mono text-xs text-muted-foreground md:w-10">Nº {m.rank}</span>
      </span>
    </li>
  )
}

function Phases({ metrics }: { metrics: TeamProfileMetric[] }) {
  const [all, setAll] = useState(false)
  // Collapsed, the phases the team stands out in: its tactical identity.
  const best = [...metrics].sort((a, b) => a.rank - b.rank || a.key.localeCompare(b.key)).slice(0, PHASE_PREVIEW)
  const rows = all || metrics.length <= PHASE_PREVIEW ? metrics : best

  return (
    <>
      {!all && metrics.length > PHASE_PREVIEW && (
        <p className="pb-1 text-xs text-muted-foreground">As {PHASE_PREVIEW} fases em que o time está mais bem posicionado</p>
      )}
      <ul>{rows.map((m) => <MetricRow key={m.key} m={m} />)}</ul>
      {metrics.length > PHASE_PREVIEW && (
        <button
          type="button"
          onClick={() => setAll((v) => !v)}
          className="mt-2 inline-flex min-h-11 items-center text-xs font-semibold underline-offset-2 md:min-h-0 hover:underline focus-visible:outline-2 focus-visible:outline-foreground"
        >
          {all ? 'Ver só as melhores' : `Ver todas (${metrics.length})`}
        </button>
      )}
    </>
  )
}

// The team's tactical profile in one edition (fdh-api statistics). A metric the edition has no data for is
// absent, then so is its group, then the block: the 2022 World Cup only has three of them.
export function TeamProfile({ seasonId, teamId }: { seasonId: number; teamId: number }) {
  const profiles = useTeamProfiles(seasonId)
  if (profiles.isLoading) return <Skeleton className="h-48 w-full" />

  const profile = profiles.data?.find((p) => p.team.team_id === teamId)
  if (!profile) return null

  const groups = PROFILE_GROUPS.map((g) => ({ ...g, metrics: shownMetrics(profile, g.key) })).filter((g) => g.metrics.length > 0)
  if (groups.length === 0) return null

  // The phases open too: their five best rows are the part of the block that says who the team is.
  const open: TeamProfileGroup[] = groups.filter((g) => g.key === 'phases' || g.metrics.length <= OPEN_UP_TO).map((g) => g.key)

  return (
    <section>
      <h2 className="border-b-2 border-foreground pb-3 font-display-title text-2xl leading-none">Perfil tático</h2>
      <p className="mt-2 text-xs text-muted-foreground">Posição entre {teamsCount(profile)} seleções · valores por jogo</p>
      <Accordion type="multiple" defaultValue={open}>
        {groups.map((g) => (
          <AccordionItem key={g.key} value={g.key}>
            <AccordionTrigger className="min-h-11 items-center py-2 text-[13px] font-semibold hover:no-underline md:h-10 md:min-h-0 md:py-0">
              <span>
                {g.label} <span className="font-normal text-muted-foreground">· {g.metrics.length}</span>
              </span>
            </AccordionTrigger>
            <AccordionContent>
              {g.key === 'phases' ? <Phases metrics={g.metrics} /> : <ul>{g.metrics.map((m) => <MetricRow key={m.key} m={m} />)}</ul>}
            </AccordionContent>
          </AccordionItem>
        ))}
      </Accordion>
    </section>
  )
}
