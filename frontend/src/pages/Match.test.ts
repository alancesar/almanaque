import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router-dom'
import { expect, it, vi } from 'vitest'
import Match from '@/pages/Match'

const sheet = (player_id: number, shirt_number: number) => ({
  goals: [],
  bookings: [],
  substitutions: [],
  players: [{ player_id, shirt_number, status: 1, position: 0, captain: false }],
})

vi.mock('@/lib/api', () => {
  const none = () => ({ data: undefined })
  return {
    useMatch: () => ({
      data: {
        match_id: 1,
        season_id: 1,
        match_number: 1,
        local_date: '2022-12-18T18:00:00Z',
        date: '2022-12-18T15:00:00Z',
        status: 0,
        result_type: 1,
        attendance: 0,
        stadium: {},
        home_team: { team_id: 1 },
        away_team: { team_id: 2 },
        regular_score: { home: 1, away: 0 },
      },
    }),
    useMatchDetails: () => ({ data: { home_team: sheet(1, 10), away_team: sheet(2, 77) } }),
    useMatchBroadcasts: none,
    useMatchStatistics: none,
    useOverview: none,
    useTeam: none,
    useTimeline: none,
  }
})
vi.mock('@/lib/players', () => ({ usePlayerNames: () => ({ names: new Map() }) }))
vi.mock('@/components/EditionHeader', () => ({ useEdition: () => ({}), editionTitle: () => '' }))

// The away badge stays white in both themes, so its number cannot use
// text-foreground, which turns near-white in the dark theme.
it('keeps the away shirt number dark on its white badge in both themes', () => {
  const html = renderToStaticMarkup(createElement(MemoryRouter, null, createElement(Match)))
  const badge = html.match(/<span class="([^"]*)">77<\/span>/)?.[1].split(' ')
  expect(badge).toContain('bg-white')
  expect(badge).toContain('text-ink')
  expect(badge).not.toContain('text-foreground')
})
