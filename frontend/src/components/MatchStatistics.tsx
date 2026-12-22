import { SectionHeading } from '@/components/SectionHeading'
import { fmtInt } from '@/lib/format'
import type { TeamStatRow, TeamStatRows } from '@/lib/teamStats'

// The bigger side is black and the smaller one grey: it marks the larger
// value, not the better one (more fouls is not better). A tie paints both. The
// contested possession, which is neither side's, sits striped between them.
function StatRow({ row }: { row: TeamStatRow }) {
  const total = row.home + row.away
  const homeLeads = row.home >= row.away
  const awayLeads = row.away >= row.home
  return (
    <div className="flex flex-col gap-2 border-b border-border py-3.5">
      <div className="grid grid-cols-[5.5rem_minmax(0,1fr)_5.5rem] items-baseline">
        <span className={`text-base ${homeLeads ? 'font-semibold text-foreground' : 'font-medium text-muted-foreground'}`}>{row.format(row.home)}</span>
        <span className="text-center text-sm text-muted-foreground">
          {row.label}
          {row.contested !== undefined && <span className="block text-xs">{row.format(row.contested)} em disputa</span>}
        </span>
        <span className={`text-right text-base ${awayLeads ? 'font-semibold text-foreground' : 'font-medium text-muted-foreground'}`}>{row.format(row.away)}</span>
      </div>
      <div className="flex h-1.5 gap-1" aria-hidden>
        <div className={homeLeads ? 'bg-foreground' : 'bg-foreground/20'} style={{ flex: `${total > 0 ? row.home : 1} 1 0` }} />
        {row.contested !== undefined && (
          <div
            className="bg-[repeating-linear-gradient(135deg,var(--muted-foreground)_0_2px,transparent_2px_5px)]"
            style={{ flex: `${row.contested} 1 0` }}
          />
        )}
        <div className={awayLeads ? 'bg-foreground' : 'bg-foreground/20'} style={{ flex: `${total > 0 ? row.away : 1} 1 0` }} />
      </div>
    </div>
  )
}

function TeamsHeader({ home, away }: { home: string; away: string }) {
  return (
    <div className="flex items-center justify-between pb-1 pt-5 text-xs font-bold uppercase tracking-wider">
      <span>{home}</span>
      <span>{away}</span>
    </div>
  )
}

export function MatchStatistics({ rows, homeName, awayName }: { rows: TeamStatRows; homeName: string; awayName: string }) {
  const { general, shots, attempts } = rows
  return (
    <section>
      <SectionHeading title="Estatísticas" note={<span className="text-xs">Fonte: FIFA · dados do jogo completo</span>} />
      <TeamsHeader home={homeName} away={awayName} />
      {general.map((row) => <StatRow key={row.key} row={row} />)}
      {shots.length > 0 && (
        <>
          <div className="flex items-center justify-between pb-1 pt-10 text-xs font-bold uppercase tracking-wider">
            <span>Finalizações por origem e área</span>
            {attempts && <span className="font-semibold text-muted-foreground">{fmtInt(attempts[0])} – {fmtInt(attempts[1])}</span>}
          </div>
          {shots.map((row) => <StatRow key={row.key} row={row} />)}
        </>
      )}
    </section>
  )
}
