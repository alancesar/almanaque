import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router-dom'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { Skeleton } from '@/components/ui/skeleton'
import { useTeamHistory } from '@/lib/api'
import { fmtInt, hostName, stageName, teamName } from '@/lib/format'
import type { TeamEdition } from '@/lib/types'
import { cn } from '@/lib/utils'

function campaign(e: TeamEdition) {
  if (e.champion) return 'Campeão'
  if (e.runner_up) return 'Vice-campeão'
  return stageName({ name: e.stage })
}

function Total({ value, label, className }: { value: ReactNode; label: string; className?: string }) {
  return (
    <div className="flex flex-col gap-1">
      <span className={cn('font-display-title text-[32px] leading-8 md:text-[40px] md:leading-10', className)}>{value}</span>
      <span className="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground md:text-xs">{label}</span>
    </div>
  )
}

const COLS = 'w-14 shrink-0 text-right'

export default function TeamHistoryPage() {
  const teamId = Number(useParams().teamId)
  const history = useTeamHistory(teamId)
  const h = history.data

  if (history.isError) {
    return (
      <main className="page-x py-16 text-center text-muted-foreground">
        Este time não disputou nenhuma Copa do Mundo.{' '}
        <Link to="/teams" className="underline">Ver todos os times</Link>
      </main>
    )
  }

  return (
    <main className="pb-16">
      <div className="page-x border-b border-border pb-4 pt-6 md:pb-8 md:pt-10">
        <Crumbs
          items={[{ label: 'Início', to: '/' }, { label: 'Times', to: '/teams' }, { label: h ? teamName(h) : '…' }]}
        />
        {h ? (
          <div className="flex items-center gap-3.5 pt-4 md:gap-6 md:pt-5">
            <Flag code={h.country_code} w={72} h={48} className="hidden md:block" />
            <Flag code={h.country_code} w={56} h={38} className="md:hidden" />
            <div className="flex flex-col gap-1.5">
              <h1 className="font-display-title text-[56px] leading-[52px] md:text-[96px] md:leading-[88px]">{teamName(h)}</h1>
              <span className="hidden text-sm text-muted-foreground md:block">
                {h.confederation_code} · Copa do Mundo FIFA · {h.editions} {h.editions > 1 ? 'edições' : 'edição'}
              </span>
            </div>
          </div>
        ) : (
          <Skeleton className="mt-5 h-24 w-96" />
        )}
      </div>

      {h && (
        <>
          <div className="page-x grid grid-cols-2 gap-y-4 border-b border-border py-5 md:flex md:justify-between md:py-6">
            <Total value={h.played} label="Jogos" />
            <Total value={h.titles} label="Títulos" className="md:order-last" />
            <Total
              value={
                <>
                  <span className="text-success">{h.won}</span> · {h.drawn} · <span className="text-destructive">{h.lost}</span>
                </>
              }
              label="V · E · D"
            />
            <Total value={`${fmtInt(h.goals_for)} : ${fmtInt(h.goals_against)}`} label="Gols pró : contra" />
            <div className="hidden md:block">
              <Total value={h.points} label="Pontos" />
            </div>
          </div>

          <div className="page-x mt-8">
            <div className="flex items-baseline justify-between border-b-2 border-foreground pb-3 md:pb-4">
              <h2 className="text-base font-semibold md:text-xl">Por edição</h2>
              <span className="hidden text-sm text-muted-foreground md:block">
                Pontos: 3 por vitória, 1 por empate · disputa de pênaltis conta como empate
              </span>
            </div>
            <div className="hidden items-center border-b border-border py-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground md:flex">
              <span className="w-20 shrink-0">Ano</span>
              <span className="w-60 shrink-0">Sede</span>
              <span className="flex-1">Campanha</span>
              {['J', 'V', 'E', 'D', 'GP', 'GC'].map((c) => (
                <span key={c} className={COLS}>{c}</span>
              ))}
              <span className="w-16 shrink-0 text-right">Pts</span>
            </div>
            {h.seasons.map((e) => (
              <Link
                key={e.season_id}
                to={`/seasons/${e.season_id}/teams/${e.team.team_id}`}
                className={cn(
                  'flex items-center gap-3 border-b border-border py-3 text-sm transition-colors hover:bg-muted/50 md:h-12 md:gap-0 md:py-0',
                  e.champion && 'bg-accent/15',
                )}
              >
                <span className="font-display-title w-[52px] shrink-0 text-[26px] leading-none md:w-20 md:text-2xl">{e.year}</span>
                <span className="hidden w-60 shrink-0 text-muted-foreground md:block">
                  {e.hosts.map((c) => hostName(c)).join(', ') || '—'}
                </span>
                <span className="flex flex-1 flex-col gap-0.5 md:block">
                  <span className={cn(e.champion || e.runner_up ? 'font-bold' : 'font-semibold')}>{campaign(e)}</span>
                  <span className="text-xs text-muted-foreground md:hidden">
                    {e.won}V {e.drawn}E {e.lost}D · {e.goals_for}:{e.goals_against}
                  </span>
                </span>
                {[e.played, e.won, e.drawn, e.lost, e.goals_for, e.goals_against].map((v, i) => (
                  <span key={i} className={cn(COLS, 'hidden md:block')}>{v}</span>
                ))}
                <span className="font-bold md:w-16 md:shrink-0 md:text-right">
                  {e.points}
                  <span className="md:hidden"> pts</span>
                </span>
              </Link>
            ))}
          </div>
        </>
      )}
    </main>
  )
}
