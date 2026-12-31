import { Link, useParams } from 'react-router-dom'
import { MapPin } from 'lucide-react'
import { Crumbs } from '@/components/Crumbs'
import { editionTitle } from '@/components/EditionHeader'
import { Flag } from '@/components/Flag'
import { PhotoCredit } from '@/components/PhotoCredit'
import { SectionHeading } from '@/components/SectionHeading'
import { StadiumPhoto } from '@/components/StadiumPhoto'
import { MatchRow } from '@/pages/SeasonMatches'
import { useMatches, useSeasons, useStadium } from '@/lib/api'
import { dayKey, fmtInt, fmtCoord, fmtWeekday, mapUrl, stadiumCountry, titleCase } from '@/lib/format'
import type { Location, StadiumSeason } from '@/lib/types'

function Stat({ value, label }: { value: string; label: string }) {
  return (
    <div>
      <div className="font-display text-3xl font-extrabold">{value}</div>
      <div className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">{label}</div>
    </div>
  )
}

// OpenStreetMap's embeddable viewer: no key and no extra dependency.
function StadiumMap({ loc, name }: { loc: Location; name: string }) {
  const dLon = 0.012
  const dLat = 0.007
  const bbox = [loc.longitude - dLon, loc.latitude - dLat, loc.longitude + dLon, loc.latitude + dLat].join(',')
  const src = `https://www.openstreetmap.org/export/embed.html?bbox=${bbox}&layer=mapnik&marker=${loc.latitude},${loc.longitude}`

  return (
    <div>
      <iframe title={`Mapa: ${name}`} src={src} loading="lazy" className="h-[320px] w-full rounded-lg border border-border" />
      <a
        href={mapUrl(loc)}
        target="_blank"
        rel="noreferrer"
        className="mt-2 inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground"
      >
        <MapPin className="size-3 shrink-0" />
        <span className="tabular-nums">{fmtCoord(loc)}</span> · abrir no mapa
      </a>
    </div>
  )
}

function SeasonMatches({ stadiumId, season }: { stadiumId: number; season: StadiumSeason }) {
  const seasons = useSeasons(season.competition_id)
  const matches = useMatches(season.season_id)
  const summary = seasons.data?.find((s) => s.season_id === season.season_id)
  const here = (matches.data ?? [])
    .filter((m) => m.stadium.stadium_id === stadiumId)
    .sort((a, b) => a.date.localeCompare(b.date))

  return (
    <section>
      <div className="flex items-baseline justify-between border-b-2 border-foreground pb-2">
        <h3 className="font-display-title text-2xl leading-none">
          <Link to={`/seasons/${season.season_id}`} className="hover:underline">
            {summary ? editionTitle(summary) : season.name}
          </Link>
        </h3>
        <span className="text-sm text-muted-foreground">
          {season.matches} {season.matches === 1 ? 'jogo' : 'jogos'}
          {season.total_attendance > 0 && ` · ${fmtInt(season.total_attendance)} de público`}
        </span>
      </div>
      {here.map((m, i) => (
        <div key={m.match_id}>
          {(i === 0 || dayKey(m.local_date) !== dayKey(here[i - 1].local_date)) && (
            <p className="pt-4 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {fmtWeekday(m.local_date).replace(/^./, (c) => c.toUpperCase())}
            </p>
          )}
          <MatchRow m={m} />
        </div>
      ))}
    </section>
  )
}

export default function Stadium() {
  const stadiumId = Number(useParams().stadiumId)
  const stadium = useStadium(stadiumId)
  const s = stadium.data

  if (stadium.isError) return <main className="page-x py-16 text-muted-foreground">Estádio não encontrado.</main>
  if (!s) return <main className="page-x py-16 text-muted-foreground">Carregando…</main>

  const place = [titleCase(s.city_name ?? ''), stadiumCountry(s)].filter(Boolean).join(', ')
  const stats: [string, string][] = [
    [s.capacity ? fmtInt(s.capacity) : '—', 'Capacidade'],
    [s.opened_year ? String(s.opened_year) : '—', 'Inauguração'],
    [fmtInt(s.matches), s.matches === 1 ? 'Jogo em Copas' : 'Jogos em Copas'],
    [s.total_attendance > 0 ? fmtInt(s.total_attendance) : '—', 'Público total'],
    [s.average_attendance > 0 ? fmtInt(s.average_attendance) : '—', 'Média'],
  ]

  return (
    <main className="page-x pb-16">
      <div className="pt-6">
        <Crumbs items={[{ label: 'Competições', to: '/' }, { label: 'Estádios' }, { label: s.name }]} />
      </div>
      <div className="flex flex-col gap-6 pb-8 pt-4 md:flex-row md:items-end">
        <div className="flex flex-col gap-2 md:w-72 md:shrink-0">
          <StadiumPhoto stadium={s} className="h-40 w-full md:h-48" />
          {s.photo_credit && <PhotoCredit credit={s.photo_credit} />}
        </div>
        <div className="min-w-0">
          <h1 className="font-display-title text-[40px] leading-[44px] md:text-[64px] md:leading-[64px]">{s.name}</h1>
          <p className="mt-2 flex items-center gap-2 text-sm text-muted-foreground">
            {s.country_code && <Flag code={s.country_code} />}
            {place}
          </p>
        </div>
      </div>

      <div className="grid grid-cols-2 gap-6 border-y border-border py-5 md:grid-cols-5">
        {stats.map(([value, label]) => <Stat key={label} value={value} label={label} />)}
      </div>

      {s.location && (
        <div className="mt-10">
          <SectionHeading title="Localização" />
          <div className="mt-4">
            <StadiumMap loc={s.location} name={s.name} />
          </div>
        </div>
      )}

      <div className="mt-10">
        <SectionHeading title="Edições" note={`${s.seasons.length} ${s.seasons.length === 1 ? 'edição' : 'edições'}`} />
        <div className="mt-6 space-y-10">
          {s.seasons.map((season) => (
            <SeasonMatches key={season.season_id} stadiumId={stadiumId} season={season} />
          ))}
          {s.seasons.length === 0 && <p className="text-sm text-muted-foreground">Nenhum jogo registrado neste estádio.</p>}
        </div>
        <p className="mt-8 text-xs text-muted-foreground">
          Dados complementares (capacidade, ano de inauguração, coordenadas e fotos): openfootball/worldcup e Wikidata /
          Wikimedia Commons.
        </p>
      </div>
    </main>
  )
}
