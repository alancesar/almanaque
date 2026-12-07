import { useQueries } from '@tanstack/react-query'
import type { Squad } from './types'

// Match details carry player ids only; names come from the squads.
export function usePlayerNames(seasonId: number, teamIds: number[]) {
  const results = useQueries({
    queries: teamIds.map((id) => ({
      queryKey: ['squad', id, seasonId],
      queryFn: async () => {
        const res = await fetch(`/api/teams/${id}/seasons/${seasonId}/squad`)
        if (!res.ok) throw new Error(String(res.status))
        return (await res.json()) as Squad
      },
      enabled: id > 0,
    })),
  })
  const names = new Map<number, { name: string; short: string; number: number | null; position: number }>()
  for (const r of results) {
    for (const p of r.data?.players ?? []) {
      names.set(p.player_id, { name: p.name, short: p.short_name || p.name, number: p.jersey_num, position: p.position })
    }
  }
  return { names, loading: results.some((r) => r.isLoading) }
}
