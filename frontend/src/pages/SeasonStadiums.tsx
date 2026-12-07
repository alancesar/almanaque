import { useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { useStadiums } from '@/lib/api'
import { fmtInt } from '@/lib/format'

const COLS = 'grid grid-cols-[1fr_120px_140px_140px_160px] items-center gap-4'

const titleCase = (s: string) => s.toLowerCase().replace(/(^|[\s-])\S/g, (c) => c.toUpperCase())

function Missing({ label }: { label: string }) {
  return (
    <span className="flex items-center justify-end gap-2 text-xs text-muted-foreground">
      <span className="rounded border border-dashed border-border px-1.5 py-0.5">2ª fonte</span>
      <span className="sr-only">{label}</span>
    </span>
  )
}

export default function SeasonStadiums() {
  const seasonId = Number(useParams().seasonId)
  const stadiums = useStadiums(seasonId)
  const list = stadiums.data ?? []

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-10">
        <SectionHeading title="Estádios" note={`${list.length} estádios`} />
        <div className={`${COLS} border-b border-border py-3 text-xs font-semibold text-muted-foreground`}>
          <span>Estádio</span>
          <span className="text-right">Jogos</span>
          <span className="text-right">Público total</span>
          <span className="text-right">Média</span>
          <span className="text-right">Capacidade</span>
        </div>
        {list.map((s) => (
          <div key={s.stadium_id} className={`${COLS} h-16 border-b border-border text-sm`}>
            <span className="flex items-center gap-3">
              <Flag code={s.country_code} />
              <span>
                <span className="block font-semibold">{s.name}</span>
                <span className="block text-xs text-muted-foreground">
                  {titleCase(s.city_name)}{s.country_name ? `, ${s.country_name}` : ''}
                </span>
              </span>
            </span>
            <span className="text-right">{s.matches}</span>
            <span className="text-right">{fmtInt(s.total_attendance)}</span>
            <span className="text-right">{fmtInt(s.average_attendance)}</span>
            <Missing label="Capacidade indisponível" />
          </div>
        ))}
        <p className="mt-6 text-xs text-muted-foreground">
          Capacidade, ano de abertura e foto não vêm da FIFA e dependem de uma 2ª fonte.
        </p>
      </div>
    </main>
  )
}
