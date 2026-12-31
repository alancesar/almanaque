import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router-dom'
import { expect, it, vi } from 'vitest'
import Stadium from '@/pages/Stadium'

const stadium = {
  stadium_id: 1,
  name: 'Maracanã',
  city_id: 1,
  matches: 0,
  total_attendance: 0,
  average_attendance: 0,
  seasons: [],
}
const useStadium = vi.hoisted(() => vi.fn())

vi.mock('@/lib/api', () => ({ useStadium, useMatches: vi.fn(), useSeasons: vi.fn() }))

const text = () =>
  renderToStaticMarkup(createElement(MemoryRouter, null, createElement(Stadium))).replace(/<[^>]+>/g, '')

it('credits the photo of the stadium', () => {
  useStadium.mockReturnValue({
    data: {
      ...stadium,
      photo_url: 'https://upload.wikimedia.org/a.jpg',
      photo_credit: { author: 'Arne Müseler', source_url: 'https://commons.wikimedia.org/wiki/File:A.jpg', license: 'CC BY-SA 3.0 de' },
    },
  })

  expect(text()).toContain('Foto: Arne Müseler · CC BY-SA 3.0 de')
})

it('shows no credit without a photo', () => {
  useStadium.mockReturnValue({ data: stadium })

  expect(text()).not.toContain('Foto:')
})
