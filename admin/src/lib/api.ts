export type AvailableCompetition = {
  competition_id: number
  name: string
  gender: number
  age_type: number
  ingested: boolean
  seasons: number
  // Latest ingestion run, with the progress per season (no steps); null when
  // the competition never had one.
  last_run: IngestionRun | null
}

// Every request to the admin API goes through here: it sends the header the API
// requires on writes (CSRF) and, when the session is missing or expired, sends
// the browser to the login.
async function apiFetch(input: string, init: RequestInit = {}): Promise<Response> {
  const res = await fetch(input, {
    ...init,
    headers: { ...init.headers, 'X-Admin-Request': '1' },
  })
  if (res.status === 401) {
    window.location.assign('/api/admin/auth/login')
    // The page is leaving; keep callers from rendering an error meanwhile.
    return new Promise<Response>(() => {})
  }

  return res
}

export type Me = {
  email: string
  name: string
}

export async function getMe(): Promise<Me> {
  const res = await apiFetch('/api/admin/auth/me')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<Me>
}

export async function logout(): Promise<void> {
  const res = await fetch('/api/admin/auth/logout', {
    method: 'POST',
    headers: { 'X-Admin-Request': '1' },
  })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }
}

async function parseError(res: Response): Promise<string> {
  try {
    const body = (await res.json()) as { error?: string }
    if (body.error) return body.error
  } catch {
    // Fall back to HTTP status text when response is not JSON.
  }

  return `Erro HTTP ${res.status}`
}

export async function listAvailableCompetitions(): Promise<AvailableCompetition[]> {
  const res = await apiFetch('/api/admin/competitions')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<AvailableCompetition[]>
}

export async function requestIngestion(competitionId: number): Promise<JobRun> {
  const res = await apiFetch(`/api/admin/competitions/${competitionId}/ingest`, {
    method: 'POST',
  })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<JobRun>
}

export async function getIngestion(competitionId: number): Promise<IngestionRun> {
  const res = await apiFetch(`/api/admin/competitions/${competitionId}/ingestion`)
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<IngestionRun>
}

// Numbering of football.JobStatus and football.StatsSource on the backend.
export const JOB_STATUS = { queued: 0, running: 1, succeeded: 2, failed: 3 } as const
// Numbering of football.StepStatus.
export const STEP_STATUS = { pending: 0, running: 1, done: 2, failed: 3 } as const
export const STATS_SOURCE = { none: 0, fifa: 1, derived: 2 } as const

export type JobRun = {
  run_id: number
  // Season of a statistics run; zero for an ingestion.
  season_id: number
  // Competition of an ingestion run; zero for a statistics run.
  competition_id: number
  force: boolean
  status: number
  recompute?: {
    stats_written: boolean
    scorers_written: number
    champion_written: boolean
  }
  // What a team rankings refresh stored; absent until it finishes.
  team_rankings?: {
    male: number
    female: number
  }
  // What a stadium photos run did; absent until it finishes. rate_limited is
  // whether it stopped before the end because Wikimedia kept refusing requests.
  stadium_photos?: {
    downloaded: number
    skipped: number
    failed: number
    rate_limited: boolean
  }
  // What a player photos run did; absent until it finishes. rate_limited is the
  // same as above.
  player_photos?: {
    downloaded: number
    skipped: number
    failed: number
    rate_limited: boolean
  }
  // What a broadcasts refresh stored; absent until it finishes.
  broadcasts?: {
    countries: number
    failed: number
    matches: number
    channels: number
  }
  error: string
  requested_at: string
  // Zero time ("0001-01-01T00:00:00Z") until the run reaches that state.
  started_at: string
  finished_at: string
}

export type SeasonStats = {
  season_id: number
  season_name: string
  competition_id: number
  competition_name: string
  stats_source: number
  stats_matches_played: number
  played_matches: number
  scorers_fifa: number
  scorers_derived: number
  last_run: JobRun | null
}

export type SeasonStatsRequest = {
  queued: number
  skipped: number
}

export async function listSeasonStats(): Promise<SeasonStats[]> {
  const res = await apiFetch('/api/admin/seasons/stats')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<SeasonStats[]>
}

export async function recomputeSeasonStats(seasonId: number, force: boolean): Promise<JobRun> {
  const res = await apiFetch(`/api/admin/seasons/${seasonId}/stats/recompute?force=${force}`, {
    method: 'POST',
  })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<JobRun>
}

export async function recomputeAllSeasonStats(force: boolean): Promise<SeasonStatsRequest> {
  const res = await apiFetch(`/api/admin/seasons/stats/recompute?force=${force}`, {
    method: 'POST',
  })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<SeasonStatsRequest>
}

// Numbering of football.StadiumPhotoStatus.
export const STADIUM_PHOTO_STATUS = { missing: 0, stored: 1, failed: 2, noSource: 3 } as const

async function putCSV<T>(url: string, file: File): Promise<T> {
  const res = await apiFetch(url, {
    method: 'PUT',
    headers: { 'Content-Type': 'text/csv' },
    body: file,
  })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<T>
}

export type StadiumPhoto = {
  stadium_id: number
  name: string
  status: number
  photo_url: string
  attempts: number
  // Zero time and an empty error until a download was tried.
  last_attempt_at: string
  last_error: string
}

export type SeasonStadiumPhotos = {
  season_id: number
  photos: StadiumPhoto[]
  last_run: JobRun | null
}

export async function getSeasonStadiumPhotos(seasonId: number): Promise<SeasonStadiumPhotos> {
  const res = await apiFetch(`/api/admin/seasons/${seasonId}/stadium-photos`)
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<SeasonStadiumPhotos>
}

// Queues the download of the photos the season is missing, or of one stadium's
// (also when it is stored) when stadiumId is given.
export async function downloadStadiumPhotos(seasonId: number, stadiumId?: number): Promise<JobRun> {
  const path =
    stadiumId === undefined
      ? `/api/admin/seasons/${seasonId}/stadium-photos/download`
      : `/api/admin/seasons/${seasonId}/stadium-photos/${stadiumId}/download`
  const res = await apiFetch(path, { method: 'POST' })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<JobRun>
}

export type StadiumsImport = {
  run: JobRun
  stadiums: number
}

// Stores the stadiums of the CSV and queues the download of the photos that are
// not stored yet, of every season.
export function importStadiums(file: File): Promise<StadiumsImport> {
  return putCSV<StadiumsImport>('/api/admin/stadiums', file)
}

// The stored players by photo: each one is in a single count.
export type PlayerPhotosStatus = {
  fifa: number
  commons: number
  pending: number
  failed: number
  no_source: number
  // The first of the failed ones, by name.
  failures: { player_id: number; name: string; error: string }[]
  last_run: JobRun | null
}

export type PlayerPhotosImport = {
  run: JobRun
  players: number
  // Players of the file left out for not being in player_metadata.
  unknown: number
}

export async function getPlayerPhotos(): Promise<PlayerPhotosStatus> {
  const res = await apiFetch('/api/admin/player-photos')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<PlayerPhotosStatus>
}

// Stores the photo sources of the CSV and queues the download of the ones that
// are not stored yet.
export function importPlayerPhotos(file: File): Promise<PlayerPhotosImport> {
  return putCSV<PlayerPhotosImport>('/api/admin/player-photos', file)
}

// Stores the names of the CSV; the photos of the players are kept.
export function importPlayerNames(file: File): Promise<{ players: number }> {
  return putCSV<{ players: number }>('/api/admin/players', file)
}

export async function downloadPlayerPhotos(): Promise<JobRun> {
  const res = await apiFetch('/api/admin/player-photos/download', { method: 'POST' })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<JobRun>
}

// Numbering of football.Gender.
export const GENDER = { male: 1, female: 2 } as const

export type GenderRanking = {
  gender: number
  teams: number
  // Official date of the latest publication stored.
  published_at: string
}

export type TeamRankingsStatus = {
  genders: GenderRanking[]
  last_run: JobRun | null
}

export async function getTeamRankings(): Promise<TeamRankingsStatus> {
  const res = await apiFetch('/api/admin/rankings')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<TeamRankingsStatus>
}

export async function refreshTeamRankings(): Promise<JobRun> {
  const res = await apiFetch('/api/admin/rankings/refresh', { method: 'POST' })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<JobRun>
}

export type IngestionStep = {
  step: string
  status: number
  error: string
}

export type SeasonIngestion = {
  season_id: number
  season_name: string
  steps_total: number
  steps_done: number
  steps_failed: number
  // Only in the run detail, not in the competition list.
  steps?: IngestionStep[]
}

export type IngestionRun = JobRun & {
  seasons: SeasonIngestion[] | null
}

export type FeatureFlag = {
  name: string
  enabled: boolean
  updated_at: string
}

export async function listFeatureFlags(): Promise<FeatureFlag[]> {
  const res = await apiFetch('/api/admin/flags')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<FeatureFlag[]>
}

export async function setFeatureFlag(name: string, enabled: boolean): Promise<FeatureFlag> {
  const res = await apiFetch(`/api/admin/flags/${encodeURIComponent(name)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ enabled }),
  })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<FeatureFlag>
}

export type ReviewPlayer = {
  player_id: number
  name: string
  shirt_number: number
  position: string
}

// A substitution FIFA sent without one of its players. player_off or player_on
// is null for the missing side; candidates are the squad players that can fill it.
export type SubstitutionReview = {
  match_id: number
  season_id: number
  season_name: string
  home_team_name: string
  away_team_name: string
  team_id: number
  team_name: string
  sequence: number
  minute: string
  period: string
  player_off: ReviewPlayer | null
  player_on: ReviewPlayer | null
  candidates: ReviewPlayer[]
}

export async function listSubstitutionReviews(): Promise<SubstitutionReview[]> {
  const res = await apiFetch('/api/admin/substitution-reviews')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<SubstitutionReview[]>
}

export async function resolveSubstitutionReview(
  review: Pick<SubstitutionReview, 'match_id' | 'team_id' | 'sequence'>,
  playerId: number,
): Promise<void> {
  const res = await apiFetch(
    `/api/admin/substitution-reviews/${review.match_id}/${review.team_id}/${review.sequence}`,
    {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ player_id: playerId }),
    },
  )
  if (!res.ok) {
    throw new Error(await parseError(res))
  }
}

export type BroadcastCountry = {
  country_code: string
  created_at: string
  // Broadcasts stored for the season asked for; zero in the plain country list.
  matches: number
  channels: number
}

export type SeasonBroadcasts = {
  season_id: number
  countries: BroadcastCountry[]
  last_run: JobRun | null
}

export async function listBroadcastCountries(): Promise<BroadcastCountry[]> {
  const res = await apiFetch('/api/admin/broadcast-countries')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<BroadcastCountry[]>
}

export async function addBroadcastCountry(code: string): Promise<void> {
  const res = await apiFetch(`/api/admin/broadcast-countries/${encodeURIComponent(code)}`, { method: 'PUT' })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }
}

// The broadcasts already stored for the country stay.
export async function removeBroadcastCountry(code: string): Promise<void> {
  const res = await apiFetch(`/api/admin/broadcast-countries/${encodeURIComponent(code)}`, { method: 'DELETE' })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }
}

export async function getSeasonBroadcasts(seasonId: number): Promise<SeasonBroadcasts> {
  const res = await apiFetch(`/api/admin/seasons/${seasonId}/broadcasts`)
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<SeasonBroadcasts>
}

// Queues the refresh of the season's broadcasts for every configured country.
export async function refreshSeasonBroadcasts(seasonId: number): Promise<JobRun> {
  const res = await apiFetch(`/api/admin/seasons/${seasonId}/broadcasts/refresh`, { method: 'POST' })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<JobRun>
}
