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
