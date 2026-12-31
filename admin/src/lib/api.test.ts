import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  addBroadcastCountry,
  downloadStadiumPhotos,
  getMe,
  importPlayerNames,
  logout,
  recomputeSeasonStats,
  removeBroadcastCountry,
  resolveSubstitutionReview,
  setFeatureFlag,
} from '@/lib/api'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('admin API client', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('sends the X-Admin-Request header on API requests', async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(jsonResponse({ email: 'a@b.com', name: 'Admin' }))
    vi.stubGlobal('fetch', fetchMock)

    const me = await getMe()

    expect(me).toEqual({ email: 'a@b.com', name: 'Admin' })
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/admin/auth/me',
      expect.objectContaining({
        headers: expect.objectContaining({ 'X-Admin-Request': '1' }),
      }),
    )
  })

  it('redirects to login on 401 and keeps the promise pending', async () => {
    const assign = vi.fn()
    vi.stubGlobal('window', { location: { assign } })
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValue(new Response(null, { status: 401 })))

    let settled = false
    void getMe().then(
      () => {
        settled = true
      },
      () => {
        settled = true
      },
    )

    await vi.waitFor(() => expect(assign).toHaveBeenCalledWith('/api/admin/auth/login'))
    expect(settled).toBe(false)
  })

  it('extracts JSON error messages and falls back to HTTP status when non-JSON', async () => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValue(jsonResponse({ error: 'falha na ingestão' }, 409)))
    await expect(getMe()).rejects.toThrow('falha na ingestão')

    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValue(new Response('bad gateway', { status: 502 })))
    await expect(getMe()).rejects.toThrow('Erro HTTP 502')
  })

  it('routes stadium photo downloads for a whole season or a single stadium', async () => {
    const fetchMock = vi.fn<typeof fetch>().mockImplementation(() => Promise.resolve(jsonResponse({ run_id: 1 })))
    vi.stubGlobal('fetch', fetchMock)

    await downloadStadiumPhotos(42)
    await downloadStadiumPhotos(42, 7)

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/admin/seasons/42/stadium-photos/download',
      expect.objectContaining({ method: 'POST' }),
    )
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/admin/seasons/42/stadium-photos/7/download',
      expect.objectContaining({ method: 'POST' }),
    )
  })

  it('URL-encodes feature flag and broadcast country routes and preserves headers', async () => {
    const fetchMock = vi.fn<typeof fetch>().mockImplementation(() => Promise.resolve(jsonResponse({ name: 'a/b', enabled: true })))
    vi.stubGlobal('fetch', fetchMock)

    await setFeatureFlag('flag/a b', true)
    await addBroadcastCountry('BR/1')
    await removeBroadcastCountry('BR/1')

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/admin/flags/flag%2Fa%20b',
      expect.objectContaining({
        method: 'PUT',
        headers: { 'Content-Type': 'application/json', 'X-Admin-Request': '1' },
        body: JSON.stringify({ enabled: true }),
      }),
    )
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/admin/broadcast-countries/BR%2F1',
      expect.objectContaining({ method: 'PUT' }),
    )
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/admin/broadcast-countries/BR%2F1',
      expect.objectContaining({ method: 'DELETE' }),
    )
  })

  it('uploads CSV imports with PUT, text/csv, and X-Admin-Request', async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(jsonResponse({ players: 12 }))
    vi.stubGlobal('fetch', fetchMock)
    const file = new File(['player_id,name\n1,Pelé'], 'players.csv', { type: 'text/csv' })

    const res = await importPlayerNames(file)

    expect(res).toEqual({ players: 12 })
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/admin/players',
      expect.objectContaining({
        method: 'PUT',
        headers: { 'Content-Type': 'text/csv', 'X-Admin-Request': '1' },
        body: file,
      }),
    )
  })

  it('passes force query parameter and substitution review payload accurately', async () => {
    const fetchMock = vi.fn<typeof fetch>().mockImplementation(() => Promise.resolve(jsonResponse({ run_id: 9 })))
    vi.stubGlobal('fetch', fetchMock)

    await recomputeSeasonStats(10, true)
    await resolveSubstitutionReview({ match_id: 100, team_id: 20, sequence: 3 }, 999)
    await logout()

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/admin/seasons/10/stats/recompute?force=true',
      expect.objectContaining({ method: 'POST' }),
    )
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/admin/substitution-reviews/100/20/3',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ player_id: 999 }),
      }),
    )
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/admin/auth/logout',
      expect.objectContaining({
        method: 'POST',
        headers: { 'X-Admin-Request': '1' },
      }),
    )
  })
})
