import type { Coach, MatchEntry, Match, Stadium, Stage, Team } from './types'

// FIFA 3-letter codes → flagcdn codes. A code without one falls back to FIFA's own flag
// (fifaFlagUrl), and only a code FIFA lacks too renders a neutral box.
const FLAGS: Record<string, string> = {
  ALG: 'dz', ANG: 'ao', ARG: 'ar', AUS: 'au', AUT: 'at', BEL: 'be', BOL: 'bo', BRA: 'br', BUL: 'bg',
  CAN: 'ca', CHI: 'cl', CHN: 'cn', CIV: 'ci', CMR: 'cm', COL: 'co', CPV: 'cv', CRC: 'cr', CRO: 'hr',
  CUB: 'cu', CUW: 'cw', CZE: 'cz', DEN: 'dk', ECU: 'ec', EGY: 'eg', ENG: 'gb-eng', ESP: 'es', FRA: 'fr',
  FRG: 'de', GER: 'de', GHA: 'gh', GRE: 'gr', HAI: 'ht', HON: 'hn', HUN: 'hu', IDN: 'id', IRL: 'ie',
  IRN: 'ir', IRQ: 'iq', ISR: 'il', ITA: 'it', JAM: 'jm', JOR: 'jo', JPN: 'jp', KOR: 'kr', KSA: 'sa',
  KUW: 'kw', MAR: 'ma', MEX: 'mx', NED: 'nl', NGA: 'ng', NIR: 'gb-nir', NOR: 'no', NZL: 'nz', PAN: 'pa',
  PAR: 'py', PER: 'pe', POL: 'pl', POR: 'pt', PRK: 'kp', QAT: 'qa', ROU: 'ro', RSA: 'za', RUS: 'ru',
  SCO: 'gb-sct', SEN: 'sn', SLV: 'sv', SRB: 'rs', SUI: 'ch', SVK: 'sk', SVN: 'si', SWE: 'se', TOG: 'tg',
  TRI: 'tt', TUN: 'tn', TUR: 'tr', UAE: 'ae', UKR: 'ua', URU: 'uy', USA: 'us', UZB: 'uz', WAL: 'gb-wls',
  ZAI: 'cd', COD: 'cd', BIH: 'ba',
}

// The names that are not left to the browser (Intl.DisplayNames): the ones it does not know,
// the ones the site words differently, and the ones that change with the browser (Safari calls
// CHN "China continental").
const NAMES_PT: Record<string, string> = {
  ENG: 'Inglaterra', SCO: 'Escócia', WAL: 'País de Gales', NIR: 'Irlanda do Norte', FRG: 'Alemanha Ocidental',
  GER: 'Alemanha', TCH: 'Tchecoslováquia', URS: 'União Soviética', YUG: 'Iugoslávia', GDR: 'Alemanha Oriental',
  ZAI: 'Zaire', TRI: 'Trinidad e Tobago', COD: 'RD Congo', BIH: 'Bósnia e Herzegovina', USA: 'EUA', KOR: 'Coreia do Sul', PRK: 'Coreia do Norte',
  CHN: 'China',
}

const regionNames = new Intl.DisplayNames(['pt-BR'], { type: 'region' })

// FIFA serves a flag per country code at /picture/flags-sq-{size}/{code}: PNGs of 42x28, 70x46,
// 150x100 and 250x167 for sizes 1 to 4 (the other formats answer an empty 200). It covers 234 of
// the 235 codes of /countries, the extinct ones included (SCG), which flagcdn lacks.
function fifaFlagUrl(code: string, width: number): string | null {
  if (!/^[A-Z]{3}$/.test(code)) return null
  return `https://api.fifa.com/api/v3/picture/flags-sq-${width <= 80 ? 2 : 4}/${code}`
}

// Resolves a flag: flagcdn when it has one, otherwise FIFA's own (the extinct countries, such as
// URS, YUG, TCH and GDR, which flagcdn lacks).
export function flagUrl(code: string, width = 80): string | null {
  const iso = FLAGS[code]
  return iso ? `https://flagcdn.com/w${width}/${iso}.png` : fifaFlagUrl(code, width)
}

// PT-BR name of a FIFA country code, or fallback (the English name FIFA sent) for a code
// without one.
export function countryName(code: string, fallback: string): string {
  if (NAMES_PT[code]) return NAMES_PT[code]
  const iso = FLAGS[code]
  if (iso && iso.length === 2) {
    try {
      return regionNames.of(iso.toUpperCase()) ?? fallback
    } catch {
      return fallback
    }
  }
  return fallback
}

export function teamName(t?: Team | null): string {
  if (!t) return '—'
  return countryName(t.country_code, t.name)
}

// Country of a stadium in PT-BR; empty when the API did not send one.
export function stadiumCountry(s: Pick<Stadium, 'country_code' | 'country_name'>): string {
  return countryName(s.country_code ?? '', s.country_name ?? '')
}

// Host countries come from FIFA's country table, where an extinct country can carry
// another country's alpha-2 (FRG is "FR"), so the FIFA code wins over the ISO code.
export function hostName(c: { country_code: string; iso_2_code: string }): string {
  if (NAMES_PT[c.country_code]) return NAMES_PT[c.country_code]
  return regionName(c.iso_2_code)
}

export function regionName(iso2: string): string {
  try {
    return regionNames.of(iso2.toUpperCase()) ?? iso2
  } catch {
    return iso2
  }
}

const STAGES_PT: Record<string, string> = {
  'First stage': 'Fase de grupos',
  'Second stage': 'Segunda fase',
  'Round of 16': 'Oitavas de final',
  'Quarter-final': 'Quartas de final',
  'Semi-final': 'Semifinais',
  'Round of 32': '16 avos de final',
  'Play-off for third place': 'Disputa de 3º lugar',
  'Match for third place': 'Disputa de 3º lugar',
  'Bronze final': 'Disputa de 3º lugar',
  Final: 'Final',
  'Final round': 'Fase final',
  'Final Round': 'Fase final',
  'First Stage': 'Fase de grupos',
  'Group Stage': 'Fase de grupos',
  'Group Matches': 'Fase de grupos',
  '1st Round': 'Primeira fase',
  'Second Round': 'Segunda fase',
  'Preliminary Round': 'Fase preliminar',
}

const THIRD_PLACE = new Set(['Play-off for third place', 'Match for third place', 'Bronze final'])

export function isThirdPlace(s: Pick<Stage, 'name'>): boolean {
  return THIRD_PLACE.has(s.name)
}

export function stageName(s: Pick<Stage, 'name'>): string {
  return STAGES_PT[s.name] ?? s.name
}

export function stageShort(s: Pick<Stage, 'name'>): string {
  const map: Record<string, string> = {
    'Round of 32': '16 avos',
    'Round of 16': 'Oitavas',
    'Quarter-final': 'Quartas',
    'Semi-final': 'Semifinal',
    'Play-off for third place': 'Disputa de 3º',
    'Match for third place': 'Disputa de 3º',
    'Bronze final': 'Disputa de 3º',
    'First stage': 'Grupos',
    'First Stage': 'Grupos',
    'Group Stage': 'Grupos',
  }
  return map[s.name] ?? stageName(s)
}

export function groupName(name: string): string {
  return name.replace(/^Group /, 'Grupo ')
}

const dayMonth = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'short' })
const day2Month = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'short' })

const COMPETITIONS_PT: Record<string, string> = {
  'FIFA World Cup': 'Copa do Mundo FIFA',
  "FIFA Women's World Cup": 'Copa do Mundo Feminina FIFA',
  'FIFA Confederations Cup': 'Copa das Confederações FIFA',
  'FIFA Club World Cup': 'Mundial de Clubes FIFA',
}

const HOST_PT: Record<string, string> = {
  'South Africa': 'África do Sul',
  'Australia & New Zealand': 'Austrália e Nova Zelândia',
  Brazil: 'Brasil',
  Canada: 'Canadá',
  China: 'China',
  'China PR': 'China',
  Germany: 'Alemanha',
  'West Germany': 'Alemanha Ocidental',
  Mexico: 'México',
  Norway: 'Noruega',
  Italy: 'Itália',
  England: 'Inglaterra',
  Sweden: 'Suécia',
  France: 'França',
  Russia: 'Rússia',
  Spain: 'Espanha',
  Qatar: 'Catar',
  Uruguay: 'Uruguai',
  Switzerland: 'Suíça',
  USA: 'EUA',
  'Korea/Japan': 'Coreia/Japão',
}

function normalizeName(name: string): string {
  return name.replace(/™/g, '').replace(/\u2019/g, "'").trim()
}

export function competitionName(name: string): string {
  const clean = normalizeName(name)
  return COMPETITIONS_PT[clean] ?? clean
}

export function seasonShortLabel(seasonName: string, compName: string): string {
  const cleanSeason = normalizeName(seasonName)
  const cleanComp = normalizeName(compName)
  const stripped = cleanComp
    ? cleanSeason.replace(cleanComp, '').replace(/\s+/g, ' ').trim()
    : cleanSeason
  if (!stripped) return cleanSeason
  const yearFirst = stripped.match(/^(\d{4})\s+(.+)$/)
  const host = yearFirst ? yearFirst[2] : stripped.replace(/\s+\d{4}$/, '')
  const year = yearFirst ? yearFirst[1] : stripped.match(/(\d{4})$/)?.[1]
  if (year && host && host !== year) {
    return `${HOST_PT[host] ?? host} ${year}`
  }
  return HOST_PT[stripped] ?? stripped
}

export function genderLabel(gender: number): string {
  if (gender === 1) return 'Masculino'
  if (gender === 2) return 'Feminino'
  return '—'
}

const AGE_TYPES_PT: Record<number, string> = {
  1: 'Sub-17',
  2: 'Sub-18',
  3: 'Sub-19',
  4: 'Sub-20',
  5: 'Olímpico',
  6: 'Olímpico Juvenil',
  7: 'Principal',
  8: 'Sub-13',
  9: 'Sub-14',
  10: 'Sub-15',
  11: 'Sub-16',
  12: 'Sub-21',
  13: 'Sub-22',
  14: 'Sub-23',
}

export function ageTypeLabel(ageType: number): string {
  return AGE_TYPES_PT[ageType] ?? ''
}

export function competitionMeta(gender: number, ageType: number): string {
  const g = gender === 1 || gender === 2 ? genderLabel(gender) : ''
  const a = ageTypeLabel(ageType)
  return [g, a].filter(Boolean).join(' · ')
}

// Dates arrive with the local offset; read the wall-clock part so the
// browser's timezone does not shift the match day.
export function wall(iso: string): Date {
  const m = iso.match(/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})/)
  if (!m) return new Date(iso)
  return new Date(+m[1], +m[2] - 1, +m[3], +m[4], +m[5])
}

// A season's own dates are calendar days stored at midnight UTC (`end_date`), and the
// API serializes them in the server's offset (2022-12-18T00:00Z arrives as
// 2022-12-17T21:00-03:00). Reading the wall clock of that offset moves them to the
// previous day, so read the UTC day instead.
export function utcDay(iso: string): Date {
  const d = new Date(iso)
  return new Date(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate())
}

export const fmtUtcDayMonth = (iso: string) => dayMonth.format(utcDay(iso)).replace('.', '').replace(' de ', ' ')
export const utcYear = (iso: string) => utcDay(iso).getFullYear()

export const fmtDayMonth = (iso: string) => dayMonth.format(wall(iso)).replace('.', '').replace(' de ', ' ')
export const fmtDayMonthYear = (iso: string) => `${fmtDayMonth(iso)} ${wall(iso).getFullYear()}`
export const fmtDateShort = (iso: string) =>
  `${day2Month.format(wall(iso)).replace('.', '').replace(' de ', ' ')} ${wall(iso).getFullYear()}`
export const fmtTime = (iso: string) =>
  wall(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
export const fmtWeekday = (iso: string) =>
  `${new Intl.DateTimeFormat('pt-BR', { weekday: 'long' }).format(wall(iso))}, ${fmtDayMonth(iso)}`
export const dayKey = (iso: string) => iso.slice(0, 10)
export const fmtInt = (n: number) => n.toLocaleString('pt-BR')
export const fmtDec = (n: number, d = 2) => n.toLocaleString('pt-BR', { maximumFractionDigits: d, minimumFractionDigits: d })

export function seasonYear(iso: string): number {
  return wall(iso).getFullYear()
}

// match_status values (football.MatchStatus). A ToBePlayed match has no score:
// the API sends 0–0 and team_id 0 for a side still to be decided.
export const MATCH_PLAYED = 0
export const MATCH_TO_BE_PLAYED = 1
export const isUpcoming = (m: Pick<Match, 'match_status'>) => m.match_status === MATCH_TO_BE_PLAYED

// Label for one side of a match: the team, or its bracket slot ("1A", "W61")
// while FIFA has not decided it.
export function sideLabel(m: MatchEntry, side: 'home' | 'away'): string {
  if (m[`${side}_team`].team_id > 0) return teamName(m[side])
  const ph = side === 'home' ? m.place_holder_home : m.place_holder_away
  return ph || 'A definir'
}

export function winnerOf(m: Match): number | null {
  if (isUpcoming(m)) return null
  if (m.winner_id) return m.winner_id
  const { home, away } = m.regular_score
  if (home > away) return m.home_team.team_id
  if (away > home) return m.away_team.team_id
  const pen = m.penalty_shootout_score
  if (pen && pen.home > pen.away) return m.home_team.team_id
  if (pen && pen.away > pen.home) return m.away_team.team_id
  return null
}

export function matchOutcome(m: Match): 'penalties' | 'extra' | 'regular' {
  if (m.result_type === 2) return 'penalties'
  if (m.result_type === 3) return 'extra'
  return 'regular'
}

const STAGE_LEAGUE = 2

// The match that decided the title. Normally the "Final" stage's match; an
// edition decided in a final league round (Brazil 1950) has none, so the
// champion's last match of that round stands in for it. Undefined while it has
// not been played or the edition has no such match.
export function finalOf(matches: MatchEntry[], championId?: number): MatchEntry | undefined {
  const final = matches.find((m) => m.stage.name === 'Final')
  if (final) return isUpcoming(final) ? undefined : final
  if (!championId || matches.length === 0) return undefined
  const lastOrder = Math.max(...matches.map((m) => m.stage.order))
  return matches
    .filter((m) => m.stage.order === lastOrder && m.stage.type === STAGE_LEAGUE && !isUpcoming(m))
    .filter((m) => m.home_team.team_id === championId || m.away_team.team_id === championId)
    .sort((a, b) => b.date.localeCompare(a.date))[0]
}

// True for the match finalOf picked when it is not a match of a "Final" stage.
export const isDerivedFinal = (m: MatchEntry) => m.stage.name !== 'Final'

// "45'+7'" → sortable number (45.07). Empty / unparsable → 0.
export function minuteValue(minute: string): number {
  const m = minute.match(/^(\d+)'?(?:\+(\d+)'?)?/)
  if (!m) return 0
  return +m[1] + (m[2] ? +m[2] / 100 : 0)
}

export function fmtMinute(minute: string): string {
  return minute || '—'
}

// FIFA sometimes sends period 0, FullTime, or even PenaltyShootout for cards
// shown after the whistle; derive the period from the minute instead.
export function periodOf(period: number, minute: string): number {
  if (period === 3 || period === 5 || period === 7 || period === 9) return period
  const v = Math.floor(minuteValue(minute))
  if (v <= 45) return 3
  if (v <= 90) return 5
  if (v <= 105) return 7
  return 9
}

export const SHOOTOUT = 11

// The API serves the stadium photos it stored; a stadium without a source
// photo has nothing to ask for. The version changes with the source, so that a
// cached image is never shown with the credit of the one that replaced it.
export function stadiumPhotoUrl(s: { stadium_id: number; photo_url?: string }): string | undefined {
  if (!s.photo_url) return undefined

  const source = s.photo_url.split('/').at(-1) ?? ''

  return `/api/stadiums/${s.stadium_id}/photo?v=${encodeURIComponent(source)}`
}

const LOWER_WORDS = new Set(['de', 'da', 'do', 'das', 'dos', 'e', 'la', 'el', 'del', 'du', 'of', 'the', 'on', 'upon'])

// FIFA often sends city names in upper case ("ATLANTA", "MEXICO CITY"). A name that
// is all caps becomes Title Case, with the small linking words ("de", "of", "upon") lower case
// unless first, and hyphen, apostrophe and slash parts capitalized; any other name is returned as is.
export function titleCaseCity(s: string): string {
  if (!s || s !== s.toUpperCase() || s === s.toLowerCase()) return s
  return s
    .split(' ')
    .map((word, i) => {
      const lower = word.toLocaleLowerCase('pt-BR')
      if (i > 0 && LOWER_WORDS.has(lower)) return lower
      return lower.replace(/(^|[-'’/])(\p{L})/gu, (_, sep: string, c: string) => sep + c.toLocaleUpperCase('pt-BR'))
    })
    .join(' ')
}

// "Estádio · Cidade, País" for a match header; parts the API did not send are left out.
export function venueLabel(stadium: Pick<Stadium, 'name' | 'city_name' | 'country_code' | 'country_name'>): string {
  const place = [titleCaseCity(stadium.city_name ?? ''), stadiumCountry(stadium)].filter(Boolean).join(', ')
  return [stadium.name, place].filter(Boolean).join(' · ')
}

export const titleCase = (s: string) => s.toLowerCase().replace(/(^|[\s-])\S/g, (c) => c.toUpperCase())

// The API serves the photo it has stored, FIFA's or else Wikimedia Commons', and answers 404
// for the players it has none of, so the caller shows a placeholder.
export const playerPhotoUrl = (playerId: number) => `/api/players/${playerId}/photo`

// First letters of the first and last words of a name: "Kylian Mbappe" is "KM".
export function initials(name: string): string {
  const words = name.split(/\s+/).filter(Boolean)
  if (words.length === 0) return ''
  const first = words[0][0]
  return (words.length === 1 ? first : first + words[words.length - 1][0]).toUpperCase()
}

// A birth date is a calendar day at midnight UTC, and FIFA's missing one arrives as the
// zero time (year 1): that is "unknown", not a person born in year 1.
export function birthDay(iso?: string): Date | null {
  // Read the year off the string: new Date(1, 0, 1) is 1901, so utcDay cannot tell year 1.
  if (!iso || Number(iso.slice(0, 4)) < 1850) return null
  const d = utcDay(iso)
  return Number.isNaN(d.getTime()) ? null : d
}

// football.CoachRole 0 is the manager; the API lists the manager first.
export const MANAGER = 0
export const headCoach = (coaches: Coach[]) => coaches.find((c) => c.role === MANAGER)

export const fmtBirth = (birth: Date) => `${dayMonth.format(birth).replace('.', '').replace(' de ', ' ')} ${birth.getFullYear()}`

export function fmtCoord(loc: { latitude: number; longitude: number }): string {
  const lat = `${fmtDec(Math.abs(loc.latitude), 4)}° ${loc.latitude >= 0 ? 'N' : 'S'}`
  const lon = `${fmtDec(Math.abs(loc.longitude), 4)}° ${loc.longitude >= 0 ? 'E' : 'O'}`
  return `${lat}, ${lon}`
}

export function mapUrl(loc: { latitude: number; longitude: number }): string {
  return `https://www.openstreetmap.org/?mlat=${loc.latitude}&mlon=${loc.longitude}#map=15/${loc.latitude}/${loc.longitude}`
}

// AWARDS mirrors football.AwardKind (backend/pkg/football/award.go).
export const AWARDS: Record<number, { label: string; short: string }> = {
  1: { label: 'Bola de Ouro', short: 'Bola de Ouro' },
  2: { label: 'Bola de Prata', short: 'Bola de Prata' },
  3: { label: 'Bola de Bronze', short: 'Bola de Bronze' },
  4: { label: 'Chuteira de Ouro', short: 'Chuteira de Ouro' },
  5: { label: 'Chuteira de Prata', short: 'Chuteira de Prata' },
  6: { label: 'Chuteira de Bronze', short: 'Chuteira de Bronze' },
  7: { label: 'Luva de Ouro', short: 'Luva de Ouro' },
  8: { label: 'Melhor Jovem', short: 'Melhor Jovem' },
}
// MAIN_AWARDS are the awards shown on the players landing, in display order.
export const MAIN_AWARDS = [4, 1, 7, 8]
export const awardLabel = (kind: number) => AWARDS[kind]?.label ?? 'Prêmio'
// FIFA shouts the surname ("Lionel MESSI") and the curated names do not ("Virgil van Dijk",
// "Ally McCoist"), so only the words with capitals in a row are recased. Two leading
// consonants are initials ("CJ Bott"), while a trailing "JR" is not.
export const playerName = (p: { name: string; short_name: string }) =>
  (p.name || p.short_name).split(' ').map((w, i) => (/\p{Lu}{2}/u.test(w) && !(i === 0 && /^[B-DF-HJ-NP-TV-XZ]{2}$/.test(w)) ? titleCase(w) : w)).join(' ')

// The words of a name, so that "Hee-chan Hwang" and "Hwang Hee-chan" compare as the same.
const nameWords = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().split(/[\s-]+/)

/** The name in full ("Edson Arantes do Nascimento"), or undefined when playerName already says it all. */
export const playerFullName = (p: { name: string; short_name: string; full_name?: string }) =>
  p.full_name && nameWords(p.full_name).some((w) => !nameWords(playerName(p)).includes(w)) ? p.full_name : undefined
