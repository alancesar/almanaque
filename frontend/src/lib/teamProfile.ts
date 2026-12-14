import { fmtDec } from '@/lib/format'
import type { TeamProfile, TeamProfileGroup, TeamProfileMetric } from '@/lib/types'

// The families of the profile, in the order the block shows them.
export const PROFILE_GROUPS: { key: TeamProfileGroup; label: string }[] = [
  { key: 'threat', label: 'Ameaça e controle' },
  { key: 'physical', label: 'Físico' },
  { key: 'linebreaks', label: 'Linhas quebradas' },
  { key: 'phases', label: 'Fases de jogo' },
]

// The order of the sort Select (Paper 09c): the long families first, "Campanha" is the default above them.
export const SORT_GROUPS: TeamProfileGroup[] = ['phases', 'linebreaks', 'threat', 'physical']

// PT-BR labels, by the metric key of the API. A key with no label is not shown: the API can add a metric
// before the frontend knows how to name it.
export const METRIC_LABELS: Record<string, string> = {
  xg: 'Gols esperados (xG)',
  threat: 'Ameaça',
  'pitch-control': 'Controle de campo (média)',
  possession: 'Posse de bola (média)',
  'forced-turnovers': 'Bolas recuperadas forçadas',
  distance: 'Distância percorrida',
  'high-speed-running': 'Distância em corrida de alta velocidade',
  'high-speed-sprinting': 'Distância em sprint',
  sprints: 'Sprints',
  'linebreaks-attempted': 'Quebras de linha tentadas',
  'linebreaks-completed': 'Quebras de linha completas',
  'linebreaks-under-pressure': 'Quebras de linha sob pressão',
  'linebreaks-all-lines': 'Quebras de linha em todas as linhas',
  'phase-build-up-opposed': 'Construção com oposição',
  'phase-build-up-unopposed': 'Construção sem oposição',
  'phase-progression': 'Progressão',
  'phase-final-third': 'Terço final',
  'phase-set-pieces': 'Bola parada',
  'phase-long-ball': 'Bola longa',
  'phase-high-block': 'Bloco alto',
  'phase-mid-block': 'Bloco médio',
  'phase-low-block': 'Bloco baixo',
  'phase-high-press': 'Pressão alta',
  'phase-mid-press': 'Pressão média',
  'phase-low-press': 'Pressão baixa',
  'phase-counter-press': 'Contrapressão',
  'phase-counterattack': 'Contra-ataque',
  'phase-attacking-transition': 'Transição ofensiva',
  'phase-defensive-transition': 'Transição defensiva',
  'phase-recovery': 'Recuperação',
}

// Display order inside a group: the keys above, in the order they are written.
const ORDER = new Map(Object.keys(METRIC_LABELS).map((key, i) => [key, i]))

export const PHASE_PREVIEW = 5

export function metricLabel(key: string): string | undefined {
  return METRIC_LABELS[key]
}

// What the profile shows of a metric: only those with a label, in display order.
export function shownMetrics(profile: TeamProfile, group?: TeamProfileGroup): TeamProfileMetric[] {
  return profile.metrics
    .filter((m) => m.key in METRIC_LABELS && (!group || m.group === group))
    .sort((a, b) => (ORDER.get(a.key) ?? 0) - (ORDER.get(b.key) ?? 0))
}

export function fmtMetric(m: Pick<TeamProfileMetric, 'key' | 'unit' | 'value'>): string {
  switch (m.unit) {
    case '%':
      return `${fmtDec(m.value, 1)}%`
    case 'km':
      return `${fmtDec(m.value, 1)} km`
    default:
      return fmtDec(m.value, m.key === 'xg' ? 2 : 1)
  }
}

// Place among the teams of the edition as 0-100: the first is 100 and the last 0. It says where a team
// stands on the metric, not whether that is good (a high block is not better than a low one).
export function percentile(rank: number, of: number): number {
  return of <= 1 ? 100 : ((of - rank) / (of - 1)) * 100
}

// The radar's axes, one per family of the game. `short` is the label that fits a phone.
export const RADAR_AXES: { key: string; label: string; short: string }[] = [
  { key: 'xg', label: 'xG', short: 'xG' },
  { key: 'possession', label: 'Posse', short: 'Posse' },
  { key: 'linebreaks-completed', label: 'Linhas quebradas completas', short: 'Quebras completas' },
  { key: 'phase-high-press', label: 'Pressão alta', short: 'Pressão alta' },
  { key: 'forced-turnovers', label: 'Recuperações forçadas', short: 'Recup. forçadas' },
  { key: 'high-speed-running', label: 'Distância em alta velocidade', short: 'Alta velocidade' },
]

// Fewer axes than this draw a triangle or a line, not a profile.
export const MIN_RADAR_AXES = 5

export const metricOf = (p: TeamProfile, key: string) => p.metrics.find((m) => m.key === key)

// The axes at least one team of the edition has data for.
export const availableAxes = (profiles: TeamProfile[]) =>
  RADAR_AXES.filter((a) => profiles.some((p) => metricOf(p, a.key)))

// The axes both teams of a pair have data for: a missing one is left out, never drawn as last place.
export const sharedAxes = (axes: typeof RADAR_AXES, a: TeamProfile, b: TeamProfile) =>
  axes.filter((axis) => metricOf(a, axis.key) && metricOf(b, axis.key))

// Number of teams FIFA has statistics for in the edition (the biggest `of` of the profile).
export const teamsCount = (profile: TeamProfile) => profile.metrics.reduce((n, m) => Math.max(n, m.of), 0)

// The sort options of the edition's teams: the metrics at least one team has data for, by family, in the
// order of SORT_GROUPS. A family with no metric is left out.
export function sortOptions(profiles: TeamProfile[]) {
  return SORT_GROUPS.map((group) => ({
    group,
    label: PROFILE_GROUPS.find((g) => g.key === group)?.label ?? group,
    metrics: Object.entries(METRIC_LABELS)
      .filter(([key]) => profiles.some((p) => metricOf(p, key)?.group === group))
      .map(([key, label]) => ({ key, label })),
  })).filter((o) => o.metrics.length > 0)
}
