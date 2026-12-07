import { Link } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { SectionHeading } from '@/components/SectionHeading'
import { Skeleton } from '@/components/ui/skeleton'
import { useCompetitions, useSeasons } from '@/lib/api'
import { fmtInt, seasonYear, teamName } from '@/lib/format'

function Stat({ value, label, accent }: { value: string; label: string; accent?: boolean }) {
  return (
    <div>
      <div className={`font-display-title text-[56px] leading-none ${accent ? 'text-accent' : ''}`}>{value}</div>
      <div className="mt-1 text-sm text-nav-muted">{label}</div>
    </div>
  )
}

export default function Home() {
  const competitions = useCompetitions()
  const seasons = useSeasons(17)
  const latest = seasons.data?.[0]

  const titles = new Map<string, { n: number; name: string }>()
  for (const s of seasons.data ?? []) {
    if (!s.champion) continue
    const cur = titles.get(s.champion.country_code) ?? { n: 0, name: teamName(s.champion) }
    titles.set(s.champion.country_code, { n: cur.n + 1, name: cur.name })
  }
  const top = [...titles.entries()].sort((a, b) => b[1].n - a[1].n)[0]

  return (
    <main>
      <section className="border-b border-border">
        <div className="page-x flex items-end justify-between pb-14 pt-[72px]">
          <div>
            <p className="mb-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              Dados oficiais da FIFA · 1930 – {latest ? seasonYear(latest.start_date) : '2026'}
            </p>
            <h1 className="font-display-title text-hero leading-[104px] tracking-[-0.01em]">
              Cada jogo.<br />Cada gol.<br />Desde 1930<span className="text-accent">.</span>
            </h1>
          </div>
          <div className="w-[360px] pb-3">
            <p className="mb-6 text-base text-muted-foreground">
              Navegue por competições, edições e partidas: placares, escalações, gols, cartões e substituições, minuto a minuto.
            </p>
            <div className="flex gap-3">
              {latest && (
                <Button asChild>
                  <Link to={`/seasons/${latest.season_id}`}>Ver Copa {seasonYear(latest.start_date)}</Link>
                </Button>
              )}
              <Button variant="outline" asChild>
                <Link to="/competitions/17">Todas as edições</Link>
              </Button>
            </div>
          </div>
        </div>
      </section>

      <section className="page-x py-12">
        <SectionHeading title="Competições" note={`${competitions.data?.length ?? 0} disponível`} />
        <div className="mt-6 flex gap-6">
          {competitions.isLoading && <Skeleton className="h-[252px] flex-[2]" />}
          {competitions.data?.map((c) => (
            <Link
              key={c.competition_id}
              to={`/competitions/${c.competition_id}`}
              className="flex h-[252px] flex-[2] flex-col justify-between rounded-lg bg-foreground p-8 text-white"
            >
              <div>
                <p className="text-xs font-semibold uppercase tracking-wide text-accent">Masculino · Seleções</p>
                <h3 className="font-display-title mt-2 text-[44px] leading-none">Copa do Mundo FIFA</h3>
              </div>
              <div className="flex items-end justify-between">
                <div className="flex gap-10">
                  <Stat value={fmtInt(c.seasons)} label="edições" />
                  <Stat value={fmtInt(c.matches)} label="jogos" />
                  <Stat value={fmtInt(c.goals)} label="gols" />
                  {top && <Stat value={`${top[0]} ${top[1].n}×`} label="maior campeão" accent />}
                </div>
                <span className="text-sm font-medium">Ver edições →</span>
              </div>
            </Link>
          ))}
          <div className="flex h-[252px] flex-1 flex-col justify-between rounded-lg border border-dashed border-[#cfcfcf] p-8">
            <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Feminino · Seleções</p>
            <div>
              <h3 className="font-display-title mb-3 text-[28px] leading-none text-muted-foreground">Copa do Mundo Feminina FIFA</h3>
              <Badge variant="secondary">Ainda não importada</Badge>
            </div>
          </div>
        </div>
      </section>
    </main>
  )
}
