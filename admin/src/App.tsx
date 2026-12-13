import { useState } from 'react'

import { cn } from '@/lib/utils'
import { CompetitionsPage } from '@/pages/CompetitionsPage'
import { FeatureFlagsPage } from '@/pages/FeatureFlagsPage'
import { SeasonStatsPage } from '@/pages/SeasonStatsPage'

const TABS = [
  { id: 'competitions', label: 'Competições' },
  { id: 'stats', label: 'Estatísticas' },
  { id: 'flags', label: 'Flags' },
] as const

type TabId = (typeof TABS)[number]['id']

export function App() {
  const [tab, setTab] = useState<TabId>('competitions')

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
        </div>
      </nav>

      {tab === 'competitions' && <CompetitionsPage />}
      {tab === 'stats' && <SeasonStatsPage />}
      {tab === 'flags' && <FeatureFlagsPage />}
    </>
  )
}
