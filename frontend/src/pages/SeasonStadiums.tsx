import { useState } from 'react'
import { MapPin, Landmark } from 'lucide-react'
import { useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { useStadiums } from '@/lib/api'
import { fmtDec, fmtInt } from '@/lib/format'
import type { Location } from '@/lib/types'

const COLS = 'grid grid-cols-[1fr_90px_130px_130px_150px] items-center gap-4'

const titleCase = (s: string) => s.toLowerCase().replace(/(^|[\s-])\S/g, (c) => c.toUpperCase())

function fmtCoord(loc: Location): string {
  const lat = `${fmtDec(Math.abs(loc.latitude), 4)}° ${loc.latitude >= 0 ? 'N' : 'S'}`
  const lon = `${fmtDec(Math.abs(loc.longitude), 4)}° ${loc.longitude >= 0 ? 'E' : 'O'}`
  return `${lat}, ${lon}`
}

function mapUrl(loc: Location): string {
  return `https://www.openstreetmap.org/?mlat=${loc.latitude}&mlon=${loc.longitude}#map=15/${loc.latitude}/${loc.longitude}`
}

function StadiumPhoto({ src, alt }: { src?: string; alt: string }) {
  const [failed, setFailed] = useState(false)

  if (!src || failed) {
    return (
      <span className="flex h-14 w-20 shrink-0 items-center justify-center rounded-md border border-border bg-muted text-muted-foreground">
        <Landmark className="size-5" />
      </span>
    )
  }

  return (
    <img
      src={src}
      alt={alt}
      loading="lazy"
      referrerPolicy="no-referrer"
      onError={() => setFailed(true)}
      className="h-14 w-20 shrink-0 rounded-md border border-border bg-muted object-cover"
    />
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
        {list.map((s) => {
          const occupancy =
            s.capacity && s.average_attendance > 0
              ? Math.round((s.average_attendance / s.capacity) * 100)
              : null

          return (
            <div key={s.stadium_id} className={`${COLS} border-b border-border py-3.5 text-sm`}>
              <span className="flex min-w-0 items-center gap-3.5">
                <StadiumPhoto src={s.photo_url} alt={s.name} />
                <span className="min-w-0">
                  <span className="flex items-center gap-2">
                    <Flag code={s.country_code} />
                    <span className="truncate font-semibold">{s.name}</span>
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
