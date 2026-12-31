import { Link, useParams } from 'react-router-dom'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import { PhotoCredit } from '@/components/PhotoCredit'
import { PlayerPhoto } from '@/components/PlayerPhoto'
import { PlayerStatistics } from '@/components/PlayerStatistics'
import { Skeleton } from '@/components/ui/skeleton'
import { usePlayer } from '@/lib/api'
import { awardLabel, birthDay, fmtBirth, playerFullName, playerName, teamName } from '@/lib/format'

export default function PlayerPage() {
  const id = Number(useParams().playerId)
  const profile = usePlayer(id)

  if (profile.isLoading) {
    return (
      <main className="page-x py-10">
        <Skeleton className="h-40 w-full" />
      </main>
    )
  }

  if (!profile.data) {
    return (
      <main className="page-x py-10">
        <Crumbs items={[{ label: 'Início', to: '/' }, { label: 'Jogadores', to: '/players' }]} />
        <p className="py-10 text-sm text-muted-foreground">Jogador não encontrado.</p>
      </main>
    )
  }

  const { player, awards, photo_credit: photoCredit } = profile.data
  const team = awards[0]?.team
  const birth = birthDay(player.birth_date)
  const fullName = playerFullName(player)

  return (
    <main className="pb-16">
      <div className="page-x border-b border-border pb-4 pt-6 md:pb-10 md:pt-10">
        <Crumbs items={[{ label: 'Início', to: '/' }, { label: 'Jogadores', to: '/players' }, { label: playerName(player) }]} />
        <div className="flex items-end gap-5 pt-4 md:gap-8 md:pt-5">
          <PlayerPhoto
            key={id}
            playerId={id}
            name={playerName(player)}
            className="h-[110px] w-[92px] md:h-[184px] md:w-[152px]"
          />
          <div className="flex min-w-0 flex-col gap-2 pb-1 md:gap-3">
            {team && (
              <p className="flex items-center gap-2.5 text-sm text-muted-foreground">
                <Flag code={team.country_code} w={28} h={19} />
                {teamName(team)}
              </p>
            )}
            <h1 className="font-display-title text-[44px] leading-[44px] md:text-[80px] md:leading-[76px]">
              {playerName(player)}
            </h1>
            {fullName && <p className="text-sm leading-[18px] md:text-lg md:leading-6">{fullName}</p>}
            {birth && (
              // No age: FIFA does not say who died, so today's would be wrong for many.
              <p className="font-mono text-xs uppercase tracking-[0.08em] text-muted-foreground">
                Nasc. {fmtBirth(birth)}
              </p>
            )}
          </div>
        </div>
        {photoCredit && (
          <div className="pt-3 md:pt-4">
            <PhotoCredit credit={photoCredit} />
          </div>
        )}
      </div>

      <div className="page-x mt-6 flex flex-col gap-8 md:mt-10 md:gap-12">
        <PlayerStatistics playerId={id} />
        <div className="flex flex-col gap-4">
          <h2 className="font-display-title text-[32px] leading-none md:text-[40px]">Prêmios</h2>
          {awards.length === 0 ? (
            <p className="text-sm text-muted-foreground">Nenhum prêmio individual registrado.</p>
          ) : (
            <ul className="divide-y divide-border rounded-[10px] border border-border">
              {awards.map((a) => (
                <li key={`${a.season_id}-${a.kind}`}>
                  <Link
                    to={`/seasons/${a.season_id}`}
                    className="flex items-center gap-3 px-4 py-3 transition-colors hover:bg-muted/50"
                  >
                    <span className="w-12 font-mono text-sm text-muted-foreground">{a.year}</span>
                    <span className="min-w-0 flex-1 text-sm font-semibold">{awardLabel(a.kind)}</span>
                    <Flag code={a.team.country_code} w={24} h={16} />
                    <span className="hidden text-xs text-muted-foreground md:inline">{teamName(a.team)}</span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </main>
  )
}
