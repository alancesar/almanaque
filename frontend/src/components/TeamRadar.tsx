import { useEffect, useState } from 'react'
import { PolarAngleAxis, PolarGrid, PolarRadiusAxis, Radar, RadarChart } from 'recharts'
import { ChartContainer, type ChartConfig } from '@/components/ui/chart'
import { teamName } from '@/lib/format'
import { metricOf, percentile, RADAR_AXES } from '@/lib/teamProfile'
import type { TeamProfile } from '@/lib/types'

const PHONE = '(max-width: 767px)'

// True on a phone, where the axis labels have to be the short ones.
function useCompact() {
  const [compact, setCompact] = useState(() => window.matchMedia(PHONE).matches)
  useEffect(() => {
    const query = window.matchMedia(PHONE)
    const onChange = () => setCompact(query.matches)
    query.addEventListener('change', onChange)
    return () => query.removeEventListener('change', onChange)
  }, [])
  return compact
}

// Where a team stands on an axis, 0-100 among the teams of the edition; undefined when it has no data.
const axisValue = (p: TeamProfile, key: string) => {
  const m = metricOf(p, key)
  return m ? Math.round(percentile(m.rank, m.of)) : undefined
}

// Two teams side by side on the axes the edition has data for. The percentile says where a team stands,
// not whether that is good. Team A is a solid line and team B a dashed outline over an accent fill, so the
// two do not depend on colour alone; the compare panel's table carries the same numbers as text.
export function TeamRadar({ axes, a, b }: { axes: typeof RADAR_AXES; a: TeamProfile; b: TeamProfile }) {
  const compact = useCompact()
  const nameA = teamName(a.team)
  const nameB = teamName(b.team)

  const data = axes.map((axis) => ({
    axis: compact ? axis.short : axis.label,
    a: axisValue(a, axis.key),
    b: axisValue(b, axis.key),
  }))
  const config = {
    a: { label: nameA, color: 'var(--chart-1)' },
    b: { label: nameB, color: 'var(--chart-2)' },
  } satisfies ChartConfig

  return (
    <div>
      <ChartContainer config={config} className="mx-auto aspect-square max-h-[380px] w-full" aria-label={`Radar: ${nameA} contra ${nameB}`}>
        <RadarChart data={data} outerRadius="68%">
          <PolarGrid />
          <PolarAngleAxis dataKey="axis" tick={{ fontSize: compact ? 12 : 13 }} />
          <PolarRadiusAxis domain={[0, 100]} tick={false} axisLine={false} />
          <Radar dataKey="b" stroke="var(--foreground)" strokeWidth={2} strokeDasharray="5 4" fill="var(--chart-2)" fillOpacity={0.6} dot={{ r: 3, fill: 'var(--foreground)' }} />
          <Radar dataKey="a" stroke="var(--chart-1)" strokeWidth={2.5} fill="none" dot={{ r: 3.5, fill: 'var(--chart-1)' }} />
        </RadarChart>
      </ChartContainer>

      <ul className="mt-2 flex flex-wrap justify-center gap-x-6 gap-y-1 text-sm">
        <li className="flex items-center gap-2">
          <span aria-hidden className="h-0.5 w-6 bg-chart-1" />
          {nameA}
        </li>
        <li className="flex items-center gap-2">
          <span aria-hidden className="h-3 w-6 border-2 border-dashed border-foreground bg-chart-2/60" />
          {nameB}
        </li>
      </ul>

    </div>
  )
}
