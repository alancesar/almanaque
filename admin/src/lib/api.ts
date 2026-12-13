export type AvailableCompetition = {
  competition_id: number
  name: string
  gender: number
  age_type: number
  ingested: boolean
  seasons: number
}

export type IngestionResponse = {
  competition_id: number
  status: string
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
  const res = await fetch('/api/admin/competitions')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<AvailableCompetition[]>
}

export async function requestIngestion(competitionId: number): Promise<IngestionResponse> {
  const res = await fetch(`/api/admin/competitions/${competitionId}/ingest`, {
    method: 'POST',
  })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<IngestionResponse>
}

// Numbering of football.JobStatus and football.StatsSource on the backend.
export const JOB_STATUS = { queued: 0, running: 1, succeeded: 2, failed: 3 } as const
export const STATS_SOURCE = { none: 0, fifa: 1, derived: 2 } as const

export type JobRun = {
  run_id: number
  season_id: number
  force: boolean
  status: number
  recompute?: {
    stats_written: boolean
    scorers_written: number
    champion_written: boolean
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
  scorers_fifa: number
  scorers_derived: number
  last_run: JobRun | null
}

export type SeasonStatsRequest = {
  queued: number
  skipped: number
}

export async function listSeasonStats(): Promise<SeasonStats[]> {
  const res = await fetch('/api/admin/seasons/stats')
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<SeasonStats[]>
}

export async function recomputeSeasonStats(seasonId: number, force: boolean): Promise<JobRun> {
  const res = await fetch(`/api/admin/seasons/${seasonId}/stats/recompute?force=${force}`, {
    method: 'POST',
  })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<JobRun>
}

export async function recomputeAllSeasonStats(force: boolean): Promise<SeasonStatsRequest> {
  const res = await fetch(`/api/admin/seasons/stats/recompute?force=${force}`, {
    method: 'POST',
  })
  if (!res.ok) {
    throw new Error(await parseError(res))
  }

  return res.json() as Promise<SeasonStatsRequest>
}
