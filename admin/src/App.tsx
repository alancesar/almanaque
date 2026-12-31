import { useEffect, useState } from 'react'

import { getMe, logout, type Me } from '@/lib/api'
import { cn } from '@/lib/utils'
import { BroadcastsPage } from '@/pages/BroadcastsPage'
import { CompetitionsPage } from '@/pages/CompetitionsPage'
import { FeatureFlagsPage } from '@/pages/FeatureFlagsPage'
import { PlayersPage } from '@/pages/PlayersPage'
import { SeasonStatsPage } from '@/pages/SeasonStatsPage'
import { StadiumPhotosPage } from '@/pages/StadiumPhotosPage'
import { SubstitutionReviewsPage } from '@/pages/SubstitutionReviewsPage'
import { TeamRankingsPage } from '@/pages/TeamRankingsPage'

const TABS = [
  { id: 'competitions', label: 'Competições' },
  { id: 'stats', label: 'Estatísticas' },
  { id: 'stadiums', label: 'Estádios' },
  { id: 'players', label: 'Jogadores' },
  { id: 'broadcasts', label: 'Transmissões' },
  { id: 'rankings', label: 'Rankings' },
  { id: 'review', label: 'Revisão' },
  { id: 'flags', label: 'Flags' },
] as const

type TabId = (typeof TABS)[number]['id']

export function App() {
  const [tab, setTab] = useState<TabId>('competitions')
  const [me, setMe] = useState<Me | null>(null)
  const [error, setError] = useState('')
  const [loggedOut, setLoggedOut] = useState(false)

  useEffect(() => {
    // A missing session never resolves: the api client sends the browser to the login.
    getMe()
      .then(setMe)
      .catch((err: unknown) => setError(err instanceof Error ? err.message : 'Erro ao carregar a sessão'))
  }, [])

  async function handleLogout() {
    try {
      await logout()
      setLoggedOut(true)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Erro ao sair')
    }
  }

  if (loggedOut) {
    return (
      <main className="mx-auto max-w-6xl px-6 py-10 text-sm">
        <p className="mb-4">Sessão encerrada.</p>
        <a className="font-medium underline" href="/api/admin/auth/login">
          Entrar de novo
        </a>
      </main>
    )
  }

  if (error) {
    return (
      <main className="mx-auto max-w-6xl px-6 py-10 text-sm text-destructive" role="alert">
        {error}
      </main>
    )
  }

  if (!me) {
    return <main className="mx-auto max-w-6xl px-6 py-10 text-sm text-muted-foreground">Carregando…</main>
  }

  return (
    <>
      <nav className="border-b" aria-label="Seções do admin">
        <div className="mx-auto flex max-w-6xl gap-1 px-6">
          {TABS.map((item) => (
            <button
              key={item.id}
              type="button"
              aria-current={tab === item.id ? 'page' : undefined}
              onClick={() => setTab(item.id)}
              className={cn(
                '-mb-px border-b-2 px-3 py-3 text-sm font-medium transition-colors',
                tab === item.id
                  ? 'border-foreground text-foreground'
                  : 'border-transparent text-muted-foreground hover:text-foreground',
              )}
            >
              {item.label}
            </button>
          ))}
          <div className="ml-auto flex items-center gap-3 text-sm text-muted-foreground">
            <span>{me.email}</span>
            <button type="button" onClick={handleLogout} className="font-medium hover:text-foreground">
              Sair
            </button>
          </div>
        </div>
      </nav>

      {tab === 'competitions' && <CompetitionsPage />}
      {tab === 'stats' && <SeasonStatsPage />}
      {tab === 'stadiums' && <StadiumPhotosPage />}
      {tab === 'players' && <PlayersPage />}
      {tab === 'broadcasts' && <BroadcastsPage />}
      {tab === 'rankings' && <TeamRankingsPage />}
      {tab === 'review' && <SubstitutionReviewsPage />}
      {tab === 'flags' && <FeatureFlagsPage />}
    </>
  )
}
