import type { PlayerDetails } from '@/lib/types'

// Where a starter sits on the pitch: x across (0–1), y from own goal line (0, goalkeeper) to the attack (1).
export type LineupPoint = { player: PlayerDetails; x: number; y: number }

// "4-2-3-1" → [4, 2, 3, 1]. Anything that is not a formation of 10 outfield
// players (missing, no numbers, a sum other than 10) comes back as null.
export function parseTactics(tactics?: string): number[] | null {
  if (!tactics) return null
  const lines = tactics.split('-').map((s) => (/^\d+$/.test(s.trim()) ? Number(s) : NaN))
  if (lines.length < 2 || lines.some((n) => !(n >= 1))) return null
  return lines.reduce((a, b) => a + b, 0) === 10 ? lines : null
}

// FIFA's grid is x 2–18, y 1–12 (goalkeeper at y = 1). Some editions (2026,
// Women's 2019) carry no coordinates. Then the lines come from the tactics:
// FIFA's `position` does not match the formation (it looks like the squad
// position), so the starters are sorted by position and cut into 1 + the
// tactics' lines, not counted per position. Without usable tactics it falls
// back to one row per position line (GK, DEF, MID, FWD).
export function lineupPoints(starters: PlayerDetails[], tactics?: string): LineupPoint[] {
  if (starters.some((p) => p.lineup_x > 0 && p.lineup_y > 0)) {
    return starters.map((player) => ({
      player,
      x: (player.lineup_x - 2) / 16,
      y: (player.lineup_y - 1) / 11,
    }))
  }

  const formation = parseTactics(tactics)
  if (formation && starters.length === 11) {
    const sorted = [...starters].sort((a, b) => a.position - b.position || a.order - b.order)
    const sizes = [1, ...formation]
    const last = sizes.length - 1
    let from = 0
    return sizes.flatMap((size, row) => {
      const line = sorted.slice(from, from + size)
      from += size
      return line.map((player, i) => ({ player, x: (i + 1) / (line.length + 1), y: row / last }))
    })
  }

  const rowOf = (pos: number) => Math.min(Math.max(pos, 0), 3)
  const lines = [0, 1, 2, 3].map((r) => starters.filter((p) => rowOf(p.position) === r))
  return starters.map((player) => {
    const r = rowOf(player.position)
    return { player, x: (lines[r].indexOf(player) + 1) / (lines[r].length + 1), y: r / 3 }
  })
}
