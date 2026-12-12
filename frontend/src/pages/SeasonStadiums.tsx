import { MapPin } from 'lucide-react'
import { Link, useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { StadiumPhoto } from '@/components/StadiumPhoto'
import { useStadiums } from '@/lib/api'
import { fmtCoord, fmtInt, mapUrl, titleCase } from '@/lib/format'

const COLS = 'grid grid-cols-[1fr_90px_130px_130px_150px] items-center gap-4'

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
        {list.map((s) => {
          const occupancy =
            s.capacity && s.average_attendance > 0
              ? Math.round((s.average_attendance / s.capacity) * 100)
              : null

          return (
            <div key={s.stadium_id} className={`${COLS} border-b border-border py-3.5 text-sm`}>
              <span className="flex min-w-0 items-center gap-3.5">
                <Link to={`/stadiums/${s.stadium_id}`} className="shrink-0" tabIndex={-1} aria-hidden>
                  <StadiumPhoto stadium={s} className="h-14 w-20" />
                </Link>
                <span className="min-w-0">
                  <span className="flex items-center gap-2">
                    <Flag code={s.country_code} />
                    <Link to={`/stadiums/${s.stadium_id}`} className="truncate font-semibold hover:underline">{s.name}</Link>
                  </span>
                  <span className="mt-0.5 block truncate text-xs text-muted-foreground">
                    {titleCase(s.city_name)}
                    {s.country_name ? `, ${s.country_name}` : ''}
                    {s.opened_year ? ` · Inaug. ${s.opened_year}` : ''}
                  </span>
                  {s.location && (
                    <a
                      href={mapUrl(s.location)}
                      target="_blank"
                      rel="noreferrer"
                      className="mt-0.5 inline-flex items-center gap-1 text-[11px] text-muted-foreground transition-colors hover:text-foreground"
                    >
                      <MapPin className="size-3 shrink-0" />
                      <span className="tabular-nums">{fmtCoord(s.location)}</span>
                    </a>
                  )}
                </span>
              </span>
              <span className="text-right tabular-nums">{s.matches}</span>
              <span className="text-right tabular-nums">
                {s.total_attendance > 0 ? fmtInt(s.total_attendance) : '—'}
              </span>
              <span className="text-right tabular-nums">
                {s.average_attendance > 0 ? fmtInt(s.average_attendance) : '—'}
              </span>
              <span className="text-right tabular-nums">
                <span className="block">{s.capacity ? fmtInt(s.capacity) : '—'}</span>
                {occupancy !== null && (
                  <span className="block text-[11px] text-muted-foreground">{occupancy}% ocupação</span>
                )}
              </span>
            </div>
          )
        })}
        <p className="mt-6 text-xs text-muted-foreground">
          Dados complementares (capacidade, ano de inauguração, coordenadas e fotos): openfootball/worldcup e Wikidata /
          Wikimedia Commons.
        </p>
      </div>
    </main>
  )
}
