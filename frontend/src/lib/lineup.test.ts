import { describe, expect, it } from 'vitest'
import { lineupPoints, parseTactics } from '@/lib/lineup'
import type { PlayerDetails } from '@/lib/types'

const GK = 0
const DEF = 1
const MID = 2
const FWD = 3

// A starter with no coordinates, the way FIFA sends 2026.
function starter(id: number, position: number, extra: Partial<PlayerDetails> = {}): PlayerDetails {
  return { player_id: id, order: id, shirt_number: id, status: 1, captain: false, position, lineup_x: 0, lineup_y: 0, ...extra }
}

// 11 starters from the number of players FIFA calls GK, DEF, MID and FWD.
function squad(def: number, mid: number, fwd: number): PlayerDetails[] {
  const positions = [GK, ...Array(def).fill(DEF), ...Array(mid).fill(MID), ...Array(fwd).fill(FWD)]
  return positions.map((position, i) => starter(i + 1, position))
}

// The ids on each row, from the goalkeeper's up, in left-to-right order.
function rows(points: ReturnType<typeof lineupPoints>): number[][] {
  const ys = [...new Set(points.map((p) => p.y))].sort((a, b) => a - b)
  return ys.map((y) =>
    points
      .filter((p) => p.y === y)
      .sort((a, b) => a.x - b.x)
      .map((p) => p.player.player_id),
  )
}

describe('parseTactics', () => {
  it('reads the lines of a formation of 10 outfield players', () => {
    expect(parseTactics('4-2-3-1')).toEqual([4, 2, 3, 1])
    expect(parseTactics('4-4-2')).toEqual([4, 4, 2])
    expect(parseTactics('3-4-3')).toEqual([3, 4, 3])
  })

  it('returns null when there is nothing usable', () => {
    expect(parseTactics(undefined)).toBeNull()
    expect(parseTactics('')).toBeNull()
    expect(parseTactics('abc')).toBeNull()
    expect(parseTactics('10')).toBeNull() // one line is not a formation
    expect(parseTactics('4-4')).toBeNull() // adds up to 8
    expect(parseTactics('4-2-3-2')).toBeNull() // adds up to 11
    expect(parseTactics('5-5-0')).toBeNull() // an empty line
  })
})

describe('lineupPoints', () => {
  it('uses the grid when FIFA sends coordinates, whatever the tactics say', () => {
    const grid = [starter(1, GK, { lineup_x: 10, lineup_y: 1 }), starter(2, DEF, { lineup_x: 2, lineup_y: 12 })]

    const points = lineupPoints(grid, '4-4-2')

    expect(points.map(({ x, y }) => [x, y])).toEqual([
      [0.5, 0],
      [0, 1],
    ])
  })

  it('cuts the lines from the tactics, not from the positions', () => {
    // FIFA's positions say 5-3-2, the tactics say 4-2-3-1.
    const points = lineupPoints(squad(5, 3, 2), '4-2-3-1')

    expect(rows(points)).toEqual([[1], [2, 3, 4, 5], [6, 7], [8, 9, 10], [11]])
  })

  it('spaces each line evenly and the lines from the goal to the attack', () => {
    const points = lineupPoints(squad(4, 4, 2), '4-4-2')

    expect(points.filter((p) => p.y === 1 / 3).map((p) => p.x)).toEqual([0.2, 0.4, 0.6, 0.8])
    expect([...new Set(points.map((p) => p.y))]).toEqual([0, 1 / 3, 2 / 3, 1])
  })

  it('splits the midfield when the tactics have four numbers', () => {
    const points = lineupPoints(squad(4, 5, 1), '4-1-2-3')

    expect(rows(points).map((r) => r.length)).toEqual([1, 4, 1, 2, 3])
  })

  it('sorts by position, then by lineup order, whatever order they arrive in', () => {
    const arrival = squad(4, 3, 3)
    const shuffled = [arrival[7], arrival[2], arrival[10], arrival[0], arrival[5], arrival[9], arrival[1], arrival[4], arrival[8], arrival[3], arrival[6]]

    expect(rows(lineupPoints(shuffled, '4-3-3'))).toEqual(rows(lineupPoints(arrival, '4-3-3')))
  })

  it('falls back to one row per position when the tactics are missing or invalid', () => {
    const expected = [[1], [2, 3, 4, 5], [6, 7, 8], [9, 10, 11]]

    expect(rows(lineupPoints(squad(4, 3, 3)))).toEqual(expected)
    expect(rows(lineupPoints(squad(4, 3, 3), 'x-y-z'))).toEqual(expected)
    expect(rows(lineupPoints(squad(4, 3, 3), '4-4-4'))).toEqual(expected)
  })

  it('falls back when there are not 11 starters', () => {
    const ten = squad(4, 3, 3).slice(0, 10)

    expect(rows(lineupPoints(ten, '4-3-3')).map((r) => r.length)).toEqual([1, 4, 3, 2])
  })
})
