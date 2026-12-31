import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router-dom'
import { expect, it, vi } from 'vitest'
import { Layout } from '@/components/Layout'

// The nav reads window, which the node test environment does not have.
vi.mock('@/components/TopNav', () => ({ TopNav: () => null }))

// What CC BY-SA 4.0 and the database's README ask of whoever shows its data.
it('credits FIFA and the source of the player names on every page', () => {
  const html = renderToStaticMarkup(createElement(MemoryRouter, null, createElement(Layout)))

  expect(html).toContain('Dados das partidas: FIFA. Fotos dos jogadores: FIFA e Wikimedia Commons, com o crédito junto de cada foto.')
  expect(html).toContain('sem vínculo com a FIFA')
  expect(html).toContain('© 2023 Joshua C. Fjelstul, Ph.D.')
  expect(html).toContain('href="https://www.github.com/jfjelstul/worldcup"')
  expect(html).toContain('href="https://creativecommons.org/licenses/by-sa/4.0/legalcode"')
  expect(html).toContain('com alterações')
  expect(html).toContain('Nomes completos e nomes dos jogadores de 2023 e 2026:')
  expect(html).toContain('href="https://en.wikipedia.org"')
})
