import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it, vi } from 'vitest'

import { SeasonStatsPage } from '@/pages/SeasonStatsPage'

vi.mock('@/lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/lib/api')>()
  return {
    ...actual,
    listSeasonStats: vi.fn(() => new Promise(() => {})),
  }
})

vi.mock('@/lib/events', () => ({
  useAdminEvents: vi.fn(),
}))

describe('SeasonStatsPage', () => {
  it('renders the source filter group with all expected options and default selection', () => {
    const html = renderToStaticMarkup(createElement(SeasonStatsPage))

    expect(html).toContain('aria-label="Filtrar por origem das estatísticas"')

    const expectedButtons: { label: string; pressed: 'true' | 'false' }[] = [
      { label: 'Todas', pressed: 'true' },
      { label: 'Sem FIFA', pressed: 'false' },
      { label: 'Derivada', pressed: 'false' },
      { label: 'Vazia', pressed: 'false' },
      { label: 'FIFA', pressed: 'false' },
    ]

    for (const { label, pressed } of expectedButtons) {
      expect(html).toMatch(new RegExp(`<button[^>]*aria-pressed="${pressed}"[^>]*>${label}</button>`))
    }
  })
})
