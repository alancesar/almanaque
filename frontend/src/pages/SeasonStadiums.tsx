import { MapPin } from 'lucide-react'
import { Link, useParams } from 'react-router-dom'
import { EditionHeader } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { SectionHeading } from '@/components/SectionHeading'
import { StadiumPhoto } from '@/components/StadiumPhoto'
import { Skeleton } from '@/components/ui/skeleton'
import { useStadiums } from '@/lib/api'
import { fmtCoord, fmtInt, mapUrl, stadiumCountry, titleCase } from '@/lib/format'
import type { StadiumSummary } from '@/lib/types'

const COLS = 'grid grid-cols-[minmax(0,1fr)_90px_130px_130px_150px] items-center gap-4'

function occupancyOf(s: StadiumSummary): number | null {
  return s.capacity && s.average_attendance > 0 ? Math.round((s.average_attendance / s.capacity) * 100) : null
}

function stadiumMeta(s: StadiumSummary): string {
  const place = [s.city_name ? titleCase(s.city_name) : '', stadiumCountry(s)].filter(Boolean).join(', ')
  const built = s.opened_year ? `Inaug. ${s.opened_year}` : ''
  return [place, built].filter(Boolean).join(' · ')
}

function MobileStadiumRow({ s }: { s: StadiumSummary }) {
  const occupancy = occupancyOf(s)
  const meta = stadiumMeta(s)

  return (
    <article className="border-b border-border py-4">
      <div className="flex items-start gap-3">
        <Link to={`/stadiums/${s.stadium_id}`} className="shrink-0" tabIndex={-1} aria-hidden="true">
          <StadiumPhoto stadium={s} className="h-14 w-20" />
        </Link>
        <div className="min-w-0 flex-1">
          <div className="flex items-start gap-2">
            <Flag code={s.country_code ?? ''} className="mt-0.5" />
            <Link
              to={`/stadiums/${s.stadium_id}`}
              className="min-w-0 break-words text-sm font-semibold leading-5 text-foreground hover:underline"
            >
              {s.name}
            </Link>
          </div>
          {meta && <p className="mt-1 text-xs leading-4 text-muted-foreground">{meta}</p>}
          {s.location && (
            <a
              href={mapUrl(s.location)}
              target="_blank"
              rel="noreferrer"
              className="mt-1 inline-flex max-w-full items-center gap-1 text-[11px] text-muted-foreground transition-colors hover:text-foreground"
            >
              <MapPin className="size-3 shrink-0" />
              <span className="font-mono tabular-nums">{fmtCoord(s.location)}</span>
            </a>
          )}
        </div>
      </div>

      <dl className="mt-3 grid grid-cols-2 gap-x-4 gap-y-2.5 border-t border-border/70 pt-3 sm:grid-cols-4">
        <div>
          <dt className="text-[11px] font-medium text-muted-foreground">Jogos</dt>
          <dd className="mt-0.5 font-mono text-sm font-medium tabular-nums text-foreground">{fmtInt(s.matches)}</dd>
        </div>
        <div>
          <dt className="text-[11px] font-medium text-muted-foreground">Público total</dt>
          <dd className="mt-0.5 font-mono text-sm font-medium tabular-nums text-foreground">
            {s.total_attendance > 0 ? fmtInt(s.total_attendance) : '—'}
          </dd>
        </div>
        <div>
          <dt className="text-[11px] font-medium text-muted-foreground">Média</dt>
          <dd className="mt-0.5 font-mono text-sm font-medium tabular-nums text-foreground">
            {s.average_attendance > 0 ? fmtInt(s.average_attendance) : '—'}
          </dd>
        </div>
        <div>
          <dt className="text-[11px] font-medium text-muted-foreground">Capacidade</dt>
          <dd className="mt-0.5 font-mono text-sm font-medium tabular-nums text-foreground">
            <span className="block">{s.capacity ? fmtInt(s.capacity) : '—'}</span>
            {occupancy !== null && (
              <span className="block font-sans text-[11px] font-normal text-muted-foreground">
                {occupancy}% ocupação
              </span>
            )}
          </dd>
        </div>
      </dl>
    </article>
  )
}

function DesktopStadiumRow({ s }: { s: StadiumSummary }) {
  const occupancy = occupancyOf(s)
  const meta = stadiumMeta(s)

  return (
    <div className={`${COLS} border-b border-border py-3.5 text-sm`}>
      <span className="flex min-w-0 items-center gap-3.5">
        <Link to={`/stadiums/${s.stadium_id}`} className="shrink-0" tabIndex={-1} aria-hidden="true">
          <StadiumPhoto stadium={s} className="h-14 w-20" />
        </Link>
        <span className="min-w-0">
          <span className="flex items-center gap-2">
            <Flag code={s.country_code ?? ''} />
            <Link to={`/stadiums/${s.stadium_id}`} className="truncate font-semibold hover:underline">
              {s.name}
            </Link>
          </span>
          {meta && <span className="mt-0.5 block truncate text-xs text-muted-foreground">{meta}</span>}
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
      <span className="text-right tabular-nums">{s.total_attendance > 0 ? fmtInt(s.total_attendance) : '—'}</span>
      <span className="text-right tabular-nums">{s.average_attendance > 0 ? fmtInt(s.average_attendance) : '—'}</span>
      <span className="text-right tabular-nums">
        <span className="block">{s.capacity ? fmtInt(s.capacity) : '—'}</span>
        {occupancy !== null && <span className="block text-[11px] text-muted-foreground">{occupancy}% ocupação</span>}
      </span>
    </div>
  )
}

export default function SeasonStadiums() {
  const seasonId = Number(useParams().seasonId)
  const stadiums = useStadiums(seasonId)
  const list = stadiums.data ?? []
  const note = stadiums.isLoading ? undefined : `${list.length} ${list.length === 1 ? 'estádio' : 'estádios'}`

  return (
    <main className="pb-16">
      <EditionHeader seasonId={seasonId} />
      <div className="page-x mt-8 md:mt-10">
        <SectionHeading title="Estádios" note={note} />
        {stadiums.isLoading ? (
          <div className="mt-4 space-y-3">
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className="h-28 w-full bg-muted md:h-20" />
            ))}
          </div>
        ) : list.length === 0 ? (
          <p className="py-12 text-sm text-muted-foreground">Nenhum estádio registrado para esta edição.</p>
        ) : (
          <>
            <div className="md:hidden">
              {list.map((s) => (
                <MobileStadiumRow key={s.stadium_id} s={s} />
              ))}
            </div>
            <div className="hidden overflow-x-auto md:block">
              <div className="min-w-[840px]">
                <div className={`${COLS} border-b border-border py-3 text-xs font-semibold text-muted-foreground`}>
                  <span>Estádio</span>
                  <span className="text-right">Jogos</span>
                  <span className="text-right">Público total</span>
                  <span className="text-right">Média</span>
                  <span className="text-right">Capacidade</span>
                </div>
                {list.map((s) => (
                  <DesktopStadiumRow key={s.stadium_id} s={s} />
                ))}
              </div>
            </div>
          </>
        )}
        <p className="mt-6 text-xs text-muted-foreground">
          Dados complementares (capacidade, ano de inauguração, coordenadas e fotos): openfootball/worldcup e Wikidata /
          Wikimedia Commons. O crédito de cada foto está na página do estádio.
        </p>
      </div>
    </main>
  )
}
