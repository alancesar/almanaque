import { useMemo, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { ArrowLeftRight, ChevronDown } from 'lucide-react'
import { Crumbs } from '@/components/Crumbs'
import { Flag } from '@/components/Flag'
import {
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useCompetitions, useHeadToHead, useTeams } from '@/lib/api'
import {
  ageTypeLabel,
  competitionName,
  fmtDateShort,
  fmtDec,
  genderLabel,
  seasonShortLabel,
  stageShort,
  teamName,
} from '@/lib/format'
import type { HeadToHead, HeadToHeadMatch, Team } from '@/lib/types'

const ALL_COMPETITIONS = 'all'

const FORM_STYLE: Record<'W' | 'D' | 'L', { label: string; cls: string }> = {
  W: { label: 'V', cls: 'bg-success' },
  D: { label: 'E', cls: 'bg-[#3A3D45]' },
  L: { label: 'D', cls: 'bg-destructive' },
}

function matchDate(m: HeadToHeadMatch): string {
  return m.local_date || m.date
}

function scoreMargin(m: HeadToHeadMatch): number {
  return Math.abs(m.regular_score.home - m.regular_score.away)
}

// A "goleada" is a win by at least 3 goals in which the winner scored at
// least 4: 4–1 is one, 3–0 is not.
function isRout(m: HeadToHeadMatch): boolean {
  const { home, away } = m.regular_score
  return Math.abs(home - away) >= 3 && Math.max(home, away) >= 4
}

// One fixed colour per side, so the header, the bars and the tables agree.
const SIDE_A_BAR = 'bg-[#74ACDF]'
const SIDE_B_BAR = 'bg-accent'
const SIDE_A_TEXT = 'text-[#74ACDF]'
const SIDE_B_TEXT = 'text-accent'

function teamCode(t: Team): string {
  return t.country_code || t.display_name || t.short_name || t.name.slice(0, 3).toUpperCase()
}

function teamMeta(t: Team): string {
  return [t.confederation_code, t.country_code].filter(Boolean).join(' · ')
}

function resolveSideName(teamId: number, fallback: string, teamA: Team, teamB: Team): string {
  if (teamId === teamA.team_id) return teamName(teamA)
  if (teamId === teamB.team_id) return teamName(teamB)
  return fallback
}

function resolveSideCountryCode(teamId: number, teamA: Team, teamB: Team): string {
  if (teamId === teamA.team_id) return teamA.country_code
  if (teamId === teamB.team_id) return teamB.country_code
  return ''
}

function shootoutWinnerCode(m: HeadToHeadMatch, teamA: Team, teamB: Team): string {
  const pen = m.penalty_shootout_score
  let winnerId = m.winner_id ?? 0
  if (!winnerId && pen) {
    if (pen.home > pen.away) winnerId = m.home_team.team_id
    else if (pen.away > pen.home) winnerId = m.away_team.team_id
  }
  if (winnerId === teamA.team_id) return teamCode(teamA)
  if (winnerId === teamB.team_id) return teamCode(teamB)
  return ''
}

function FormBadges({ form }: { form: ('W' | 'D' | 'L')[] }) {
  if (form.length === 0) return null
  return (
    <div className="flex items-center gap-1" aria-label="Últimos resultados">
      {form.map((res, idx) => {
        const s = FORM_STYLE[res]
        return (
          <span
            key={idx}
            className={`flex size-5 shrink-0 items-center justify-center rounded-sm font-mono text-[11px] font-semibold text-white ${s.cls}`}
          >
            {s.label}
          </span>
        )
      })}
    </div>
  )
}

function CompareBar({
  label,
  left,
  right,
}: {
  label: string
  left: number
  right: number
}) {
  const total = left + right
  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <span className={`w-8 shrink-0 font-mono text-[13px] font-bold tabular-nums ${left === 0 ? 'text-muted-foreground' : 'text-foreground'}`}>
          {left}
        </span>
        <span className="min-w-0 text-center text-xs text-muted-foreground">{label}</span>
        <span className={`w-8 shrink-0 text-right font-mono text-[13px] font-bold tabular-nums ${right === 0 ? 'text-muted-foreground' : 'text-foreground'}`}>
          {right}
        </span>
      </div>
      <div className="flex h-1.5 w-full gap-[3px]">
        {total === 0 ? (
          <div className="h-full w-full rounded-full bg-muted" />
        ) : left === 0 ? (
          <div className={`h-full w-full rounded-full ${SIDE_B_BAR}`} />
        ) : right === 0 ? (
          <div className={`h-full w-full rounded-full ${SIDE_A_BAR}`} />
        ) : (
          <>
            <div className={`h-full rounded-full ${SIDE_A_BAR}`} style={{ flexGrow: left }} />
            <div className={`h-full rounded-full ${SIDE_B_BAR}`} style={{ flexGrow: right }} />
          </>
        )}
      </div>
    </div>
  )
}

function BiggestWinRow({
  label,
  match,
  teamA,
  teamB,
}: {
  label: string
  match?: HeadToHeadMatch | null
  teamA: Team
  teamB: Team
}) {
  if (!match) {
    return (
      <div className="flex items-center justify-between gap-3 border-b border-border py-2.5">
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <span className="text-[11px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">{label}</span>
          <span className="text-[13px] text-muted-foreground">Sem vitórias registradas</span>
        </div>
        <span className="shrink-0 font-mono text-xs text-muted-foreground">—</span>
      </div>
    )
  }

  const home = resolveSideName(match.home_team.team_id, match.home_team_name, teamA, teamB)
  const away = resolveSideName(match.away_team.team_id, match.away_team_name, teamA, teamB)
  const season = seasonShortLabel(match.season_name, match.competition_name)
  const stage = stageShort({ name: match.stage_name })

  return (
    <Link
      to={`/matches/${match.match_id}`}
      className="flex items-center justify-between gap-3 border-b border-border py-2.5 transition-colors hover:bg-muted/50"
    >
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-[11px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">{label}</span>
        <span className="text-[13px] font-semibold text-foreground">
          {home} {match.regular_score.home} – {match.regular_score.away} {away}
        </span>
        <span className="text-xs text-muted-foreground">
          {fmtDateShort(matchDate(match))} · {season} · {stage}
        </span>
      </div>
      <span className="shrink-0 font-mono text-xs font-semibold tabular-nums text-foreground">+{scoreMargin(match)}</span>
    </Link>
  )
}

function MatchDetailBadge({
  match,
  isBiggestWin,
  teamA,
  teamB,
}: {
  match: HeadToHeadMatch
  isBiggestWin: boolean
  teamA: Team
  teamB: Team
}) {
  if (isBiggestWin) {
    return (
      <span className="whitespace-nowrap rounded-sm bg-accent px-[7px] py-[3px] text-[11px] font-bold text-accent-foreground">
        Maior goleada
      </span>
    )
  }

  if (match.result_type === 2 && match.penalty_shootout_score) {
    const { home, away } = match.penalty_shootout_score
    const hi = Math.max(home, away)
    const lo = Math.min(home, away)
    const code = shootoutWinnerCode(match, teamA, teamB)
    return (
      <span className="whitespace-nowrap rounded-sm bg-muted px-[7px] py-[3px] font-mono text-[11px] font-semibold text-foreground">
        Pên. {hi}–{lo}{code ? ` ${code}` : ''}
      </span>
    )
  }

  if (match.result_type === 3) {
    return (
      <span className="whitespace-nowrap rounded-sm bg-muted px-[7px] py-[3px] font-mono text-[11px] font-medium text-muted-foreground">
        Prorrogação
      </span>
    )
  }

  if (match.regular_score.home === match.regular_score.away) {
    return <span className="whitespace-nowrap text-xs text-muted-foreground">Empate</span>
  }

  return <span className="whitespace-nowrap text-xs text-muted-foreground">Tempo normal</span>
}

function TeamPickerDialog({
  open,
  onOpenChange,
  title,
  currentId,
  otherId,
  gender,
  type,
  ageType,
  onSelect,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  currentId: number
  otherId: number
  gender?: number
  type?: number
  ageType?: number
  onSelect: (teamId: number) => void
}) {
  const teams = useTeams({ gender, type, ageType }, open)
  const sorted = useMemo(
    () =>
      [...(teams.data ?? [])].sort((a, b) =>
        teamName(a).localeCompare(teamName(b), 'pt-BR'),
      ),
    [teams.data],
  )

  return (
    <CommandDialog open={open} onOpenChange={onOpenChange} title={title}>
      <CommandInput placeholder="Buscar seleção por nome ou sigla…" />
      <CommandList>
        <CommandEmpty>{teams.isLoading ? 'Carregando seleções…' : 'Nenhuma seleção encontrada.'}</CommandEmpty>
        <CommandGroup heading={title}>
          {sorted.map((t) => {
            const name = teamName(t)
            const code = teamCode(t)
            const isCurrent = t.team_id === currentId
            const isOther = t.team_id === otherId
            return (
              <CommandItem
                key={t.team_id}
                value={`${name} ${t.name} ${code} ${t.confederation_code}`}
                onSelect={() => {
                  onOpenChange(false)
                  onSelect(t.team_id)
                }}
              >
                <Flag code={t.country_code} w={24} h={16} />
                <span className="min-w-0 flex-1 truncate font-medium">{name}</span>
                <span className="shrink-0 font-mono text-xs text-muted-foreground">{code}</span>
                {isCurrent && <span className="shrink-0 rounded-sm bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">Atual</span>}
                {isOther && <span className="shrink-0 rounded-sm bg-accent/20 px-1.5 py-0.5 text-[11px] text-foreground">Trocar lado</span>}
              </CommandItem>
            )
          })}
        </CommandGroup>
      </CommandList>
    </CommandDialog>
  )
}

function HeadToHeadSkeleton() {
  return (
    <main className="pb-16">
      <section className="bg-ink text-white">
        <div className="page-x flex flex-col gap-5 pb-6 pt-5 md:gap-7 md:pb-8 md:pt-7">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <Skeleton className="h-4 w-44 max-w-full bg-white/10" />
            <Skeleton className="h-8 w-full max-w-80 bg-white/10" />
          </div>
          <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 sm:gap-6 xl:flex xl:items-center xl:justify-between xl:gap-8">
            <Skeleton className="h-16 w-full bg-white/10 xl:h-20 xl:w-[340px] xl:shrink-0" />
            <Skeleton className="h-16 w-full bg-white/10 xl:order-3 xl:h-20 xl:w-[340px] xl:shrink-0" />
            <Skeleton className="h-20 w-full bg-white/10 sm:col-span-2 xl:order-2 xl:h-24 xl:w-[320px] xl:flex-1" />
          </div>
          <Skeleton className="h-1.5 w-full bg-white/10" />
          <Skeleton className="h-5 w-full bg-white/10" />
        </div>
      </section>
      <div className="page-x flex flex-col gap-10 pt-8 md:pt-10 lg:flex-row lg:items-start lg:gap-12 xl:gap-14">
        <div className="w-full min-w-0 flex-1 space-y-4">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-64 w-full" />
        </div>
        <div className="w-full shrink-0 space-y-4 lg:w-[340px] xl:w-[416px]">
          <Skeleton className="h-40 w-full" />
          <Skeleton className="h-40 w-full" />
        </div>
      </div>
    </main>
  )
}

function HeadToHeadContent({
  data,
  competitionId,
  limit,
  onCompetitionChange,
  onLimitChange,
  onSwap,
  onPickTeam,
}: {
  data: HeadToHead
  competitionId?: number
  limit: 5 | 10
  onCompetitionChange: (id?: number) => void
  onLimitChange: (next: 5 | 10) => void
  onSwap: () => void
  onPickTeam: (side: 'a' | 'b', nextTeamId: number) => void
}) {
  const [pickerSide, setPickerSide] = useState<'a' | 'b' | null>(null)
  const competitionsQuery = useCompetitions()

  const sideA = data.team_a
  const sideB = data.team_b
  const teamA = sideA.team
  const teamB = sideB.team
  const codeA = teamCode(teamA)
  const codeB = teamCode(teamB)
  const nameA = teamName(teamA)
  const nameB = teamName(teamB)

  const matchupGender =
    teamA.gender === 1 || teamA.gender === 2
      ? teamA.gender
      : teamB.gender === 1 || teamB.gender === 2
        ? teamB.gender
        : undefined
  const matchupType = teamA.type === teamB.type ? teamA.type : undefined
  const matchupAgeType =
    teamA.age_type >= 1 && teamA.age_type <= 14
      ? teamA.age_type
      : teamB.age_type >= 1 && teamB.age_type <= 14
        ? teamB.age_type
        : undefined
  const categoryParts = [
    matchupGender ? genderLabel(matchupGender) : '',
    matchupAgeType ? ageTypeLabel(matchupAgeType) : '',
  ].filter(Boolean)

  const competitionOptions = useMemo(() => {
    const stored = competitionsQuery.data ?? []
    const matching = stored.filter(
      (c) =>
        (!matchupGender || (c.gender !== 1 && c.gender !== 2) || c.gender === matchupGender) &&
        (!matchupAgeType || !c.age_type || c.age_type === matchupAgeType),
    )
    const map = new Map<number, string>()
    for (const c of matching) map.set(c.competition_id, competitionName(c.name))
    for (const c of data.competitions) map.set(c.competition_id, competitionName(c.name))
    return [...map.entries()].sort((a, b) => a[1].localeCompare(b[1], 'pt-BR'))
  }, [competitionsQuery.data, data.competitions, matchupGender, matchupAgeType])


  const shootoutParts: string[] = []
  if (sideA.penalty_shootout_wins > 0) shootoutParts.push(`${sideA.penalty_shootout_wins} pên. ${codeA}`)
  if (sideB.penalty_shootout_wins > 0) shootoutParts.push(`${sideB.penalty_shootout_wins} pên. ${codeB}`)

  const biggestId = data.biggest_win?.match_id

  return (
    <main className="pb-16">
      <section className="bg-ink text-white">
        <div className="page-x flex flex-col gap-5 pb-6 pt-5 md:gap-7 md:pb-8 md:pt-7">
          <div className="flex flex-wrap items-center justify-between gap-3 md:gap-4">
            <Crumbs
              dark
              items={[
                { label: 'Início', to: '/' },
                { label: 'Times' },
                { label: 'Confronto direto' },
              ]}
            />
            <div className="flex w-full flex-wrap items-center gap-2 sm:w-auto sm:gap-2.5">
              {categoryParts.length > 0 && (
                <div className="flex items-center gap-1.5 rounded-sm border border-[#2A2D34] bg-[#1A1C20] px-3 py-1.5 text-xs">
                  <span className="text-[#9A9EA6]">Categoria</span>
                  <span className="font-semibold text-accent">{categoryParts.join(' · ')}</span>
                </div>
              )}

              <Select
                value={competitionId ? String(competitionId) : ALL_COMPETITIONS}
                onValueChange={(v) => onCompetitionChange(v === ALL_COMPETITIONS ? undefined : Number(v))}
              >
                <SelectTrigger className="h-auto max-w-full min-w-0 rounded-sm border-[#2A2D34] bg-[#1A1C20] px-3 py-1.5 text-xs font-medium text-white hover:border-[#3A3D45] data-[size=default]:h-auto [&_svg]:text-[#9A9EA6]">
                  <span className="flex min-w-0 items-center gap-1.5">
                    <span className="shrink-0 font-normal text-[#9A9EA6]">Competição:</span>
                    <span className="truncate"><SelectValue /></span>
                  </span>
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={ALL_COMPETITIONS}>Todas as competições</SelectItem>
                  {competitionOptions.map(([id, label]) => (
                    <SelectItem key={id} value={String(id)}>
                      {label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>

              <button
                type="button"
                onClick={onSwap}
                className="flex cursor-pointer items-center gap-1.5 rounded-sm border border-[#2A2D34] bg-[#1A1C20] px-3 py-1.5 text-xs font-medium text-white transition-colors hover:border-[#3A3D45]"
              >
                <ArrowLeftRight className="size-3.5 text-accent" />
                Trocar seleções
              </button>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 sm:gap-6 xl:flex xl:items-center xl:justify-between xl:gap-8">
            <div className="order-1 flex w-full min-w-0 flex-col gap-2 xl:w-[380px] xl:shrink-0 xl:gap-2.5">
              <Tooltip>
                <TooltipTrigger asChild>
                  <button
                    type="button"
                    onClick={() => setPickerSide('a')}
                    className="group flex min-h-11 max-w-full cursor-pointer items-center gap-3 text-left xl:gap-3.5"
                  >
                    <Flag code={teamA.country_code} w={36} h={25} className="rounded-sm border-white/15 md:hidden" />
                    <Flag code={teamA.country_code} w={46} h={32} className="hidden rounded-sm border-white/15 md:block" />
                    <span className="flex min-w-0 items-center gap-2">
                      <span className="font-display-title truncate text-[32px] leading-none tracking-tight text-white md:text-[48px] md:leading-[46px] xl:text-[56px] xl:leading-[54px]">
                        {nameA}
                      </span>
                      <ChevronDown className="size-4 shrink-0 text-[#9A9EA6] transition-colors group-hover:text-white" />
                    </span>
                  </button>
                </TooltipTrigger>
                <TooltipContent>Trocar primeira seleção</TooltipContent>
              </Tooltip>
              <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1.5">
                <span className="text-xs text-[#9A9EA6]">{teamMeta(teamA)}</span>
                {sideA.form.length > 0 && <span className="text-base leading-none text-[#3A3D45]">•</span>}
                <FormBadges form={sideA.form} />
              </div>
            </div>

            <div className="order-2 flex w-full min-w-0 flex-col items-start gap-2 sm:items-end xl:order-3 xl:w-[380px] xl:shrink-0 xl:gap-2.5">
              <Tooltip>
                <TooltipTrigger asChild>
                  <button
                    type="button"
                    onClick={() => setPickerSide('b')}
                    className="group flex min-h-11 max-w-full cursor-pointer items-center gap-3 text-left sm:flex-row-reverse sm:text-right xl:gap-3.5"
                  >
                    <Flag code={teamB.country_code} w={36} h={25} className="rounded-sm border-white/15 md:hidden" />
                    <Flag code={teamB.country_code} w={46} h={32} className="hidden rounded-sm border-white/15 md:block" />
                    <span className="flex min-w-0 items-center gap-2 sm:flex-row-reverse">
                      <span className="font-display-title truncate text-[32px] leading-none tracking-tight text-white md:text-[48px] md:leading-[46px] xl:text-[56px] xl:leading-[54px]">
                        {nameB}
                      </span>
                      <ChevronDown className="size-4 shrink-0 text-[#9A9EA6] transition-colors group-hover:text-white" />
                    </span>
                  </button>
                </TooltipTrigger>
                <TooltipContent>Trocar segunda seleção</TooltipContent>
              </Tooltip>
              <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1.5 sm:flex-row-reverse">
                <span className="text-xs text-[#9A9EA6]">{teamMeta(teamB)}</span>
                {sideB.form.length > 0 && <span className="text-base leading-none text-[#3A3D45]">•</span>}
                <FormBadges form={sideB.form} />
              </div>
            </div>

            <div className="order-3 grid w-full grid-cols-3 items-start gap-2 border-t border-[#24262B] pt-4 sm:col-span-2 sm:gap-4 xl:order-2 xl:flex xl:w-auto xl:flex-1 xl:items-start xl:justify-center xl:gap-11 xl:border-t-0 xl:pt-0">
              <div className="flex min-w-0 flex-col items-center gap-1 xl:w-24 xl:shrink-0">
                <span className={`font-display-title text-[44px] leading-[40px] tracking-tight tabular-nums sm:text-[56px] sm:leading-[52px] xl:text-[88px] xl:leading-[80px] ${SIDE_A_TEXT}`}>
                  {sideA.wins}
                </span>
                <span className={`text-center text-[11px] font-semibold uppercase tracking-wide ${SIDE_A_TEXT}`}>
                  {sideA.wins === 1 ? 'Vitória' : 'Vitórias'} {codeA}
                </span>
              </div>

              <div className="flex min-w-0 flex-col items-center gap-1 xl:w-[124px] xl:shrink-0">
                <span className="font-display-title text-[44px] leading-[40px] tracking-tight text-[#9A9EA6] tabular-nums sm:text-[56px] sm:leading-[52px] xl:text-[88px] xl:leading-[80px]">
                  {data.draws}
                </span>
                <span className="text-center text-[11px] font-semibold uppercase tracking-wide text-[#9A9EA6]">
                  {data.draws === 1 ? 'Empate' : 'Empates'}
                </span>
                {shootoutParts.length > 0 && (
                  <span className="mt-0.5 rounded-sm bg-[#1F1E14] px-1.5 py-0.5 text-center font-mono text-[10px] leading-tight text-accent sm:text-[11px]">
                    {shootoutParts.join(' · ')}
                  </span>
                )}
              </div>

              <div className="flex min-w-0 flex-col items-center gap-1 xl:w-24 xl:shrink-0">
                <span className={`font-display-title text-[44px] leading-[40px] tracking-tight tabular-nums sm:text-[56px] sm:leading-[52px] xl:text-[88px] xl:leading-[80px] ${SIDE_B_TEXT}`}>
                  {sideB.wins}
                </span>
                <span className={`text-center text-[11px] font-semibold uppercase tracking-wide ${SIDE_B_TEXT}`}>
                  {sideB.wins === 1 ? 'Vitória' : 'Vitórias'} {codeB}
                </span>
              </div>
            </div>
          </div>

          <div className="flex flex-col gap-3.5 md:gap-4">
            <div className="flex h-1.5 w-full gap-[3px] overflow-hidden rounded-full">
              {data.matches_played === 0 ? (
                <div className="h-full w-full rounded-full bg-[#2A2D34]" />
              ) : (
                <>
                  {sideA.wins > 0 && (
                    <div className={`h-full rounded-full ${SIDE_A_BAR}`} style={{ flexGrow: sideA.wins }} />
                  )}
                  {data.draws > 0 && (
                    <div className="h-full rounded-full bg-[#4A4E57]" style={{ flexGrow: data.draws }} />
                  )}
                  {sideB.wins > 0 && (
                    <div className={`h-full rounded-full ${SIDE_B_BAR}`} style={{ flexGrow: sideB.wins }} />
                  )}
                </>
              )}
            </div>

            <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2.5 border-t border-[#24262B] pt-3.5">
              <div className="flex flex-wrap items-center gap-x-5 gap-y-2 text-[13px] text-[#9A9EA6] md:gap-x-7">
                <span>
                  <strong className="font-semibold text-white">{data.matches_played}</strong>{' '}
                  {data.matches_played === 1 ? 'partida disputada' : 'partidas disputadas'}
                </span>
                <span>
                  <strong className="font-semibold text-white">{data.total_goals}</strong>{' '}
                  {data.total_goals === 1 ? 'gol' : 'gols'} (
                  <strong className="font-semibold text-white">{fmtDec(data.goals_per_match)}</strong> / jogo)
                </span>
                <span>
                  Placar agregado{' '}
                  <strong className="font-semibold text-white">
                    {sideA.goals_for} – {sideB.goals_for}
                  </strong>
                </span>
                <span>
                  Sem sofrer gol{' '}
                  <strong className="font-semibold text-white">
                    {sideA.clean_sheets} – {sideB.clean_sheets}
                  </strong>
                </span>
              </div>
              {data.first_match && data.last_match && (
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1 font-mono text-xs text-[#9A9EA6] md:gap-x-4">
                  <span>1º jogo: {fmtDateShort(matchDate(data.first_match))}</span>
                  <span className="text-[#3A3D45]">|</span>
                  <span>Último: {fmtDateShort(matchDate(data.last_match))}</span>
                </div>
              )}
            </div>
          </div>
        </div>
      </section>

      <div className="page-x flex flex-col gap-10 pt-8 md:pt-10 lg:flex-row lg:items-start lg:gap-12 xl:gap-14">
        <div className="flex w-full min-w-0 flex-1 flex-col gap-10">
          <section>
            <div className="flex flex-col items-start gap-2.5 border-b-2 border-foreground pb-3 sm:flex-row sm:items-end sm:justify-between sm:gap-4">
              <div className="flex flex-col gap-1 sm:flex-row sm:flex-wrap sm:items-baseline sm:gap-x-3 sm:gap-y-0.5">
                <h2 className="font-display-title text-2xl leading-none tracking-[-0.01em]">Últimas partidas</h2>
                <span className="text-[13px] text-muted-foreground">
                  {data.recent_matches.length} de {data.matches_played} · mais recente primeiro
                </span>
              </div>
              <div className="flex shrink-0 items-center gap-0.5 rounded-sm bg-muted p-[3px]">
                {([5, 10] as const).map((n) => (
                  <button
                    key={n}
                    type="button"
                    onClick={() => onLimitChange(n)}
                    className={`cursor-pointer rounded-[3px] px-2.5 py-1.5 text-xs transition-colors md:py-1 ${
                      limit === n
                        ? 'bg-background font-semibold text-foreground'
                        : 'font-medium text-muted-foreground hover:text-foreground'
                    }`}
                  >
                    Últimas {n}
                  </button>
                ))}
              </div>
            </div>

            {data.recent_matches.length === 0 ? (
              <p className="border-b border-border py-8 text-sm text-muted-foreground">
                Nenhuma partida registrada entre {nameA} e {nameB}
                {competitionId ? ' nesta competição' : ' no dataset'}.
              </p>
            ) : (
              <>
                <div className="md:hidden">
                  {data.recent_matches.map((m) => {
                    const isBiggest = biggestId !== undefined && m.match_id === biggestId && isRout(m)
                    const home = resolveSideName(m.home_team.team_id, m.home_team_name, teamA, teamB)
                    const away = resolveSideName(m.away_team.team_id, m.away_team_name, teamA, teamB)
                    const homeCode = resolveSideCountryCode(m.home_team.team_id, teamA, teamB)
                    const awayCode = resolveSideCountryCode(m.away_team.team_id, teamA, teamB)
                    const { home: hs, away: as } = m.regular_score
                    const draw = hs === as
                    const homeCls = draw
                      ? 'font-medium text-foreground'
                      : hs > as
                        ? 'font-semibold text-foreground'
                        : 'text-muted-foreground'
                    const awayCls = draw
                      ? 'font-medium text-foreground'
                      : as > hs
                        ? 'font-semibold text-foreground'
                        : 'text-muted-foreground'

                    return (
                      <Link
                        key={m.match_id}
                        to={`/matches/${m.match_id}`}
                        className="flex flex-col gap-2.5 border-b border-border py-3.5 transition-colors hover:bg-muted/50"
                      >
                        <div className="flex items-start justify-between gap-2">
                          <div className="flex min-w-0 flex-col gap-0.5">
                            <span className="font-mono text-[11px] text-muted-foreground">
                              {fmtDateShort(matchDate(m))} · {seasonShortLabel(m.season_name, m.competition_name)}
                            </span>
                            <span className="truncate text-xs text-muted-foreground">
                              {competitionName(m.competition_name)} · {stageShort({ name: m.stage_name })}
                            </span>
                          </div>
                          <span className="shrink-0">
                            <MatchDetailBadge match={m} isBiggestWin={isBiggest} teamA={teamA} teamB={teamB} />
                          </span>
                        </div>

                        <div className="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-2.5">
                          <span className={`flex min-w-0 items-center gap-2 text-sm ${homeCls}`}>
                            {homeCode && <Flag code={homeCode} w={20} h={14} />}
                            <span className="min-w-0 truncate">{home}</span>
                          </span>
                          <span
                            className={`min-w-[52px] shrink-0 rounded-sm px-2 py-[3px] text-center font-mono text-sm font-bold tabular-nums ${
                              isBiggest ? 'bg-ink text-accent' : 'bg-muted text-foreground'
                            }`}
                          >
                            {hs} – {as}
                          </span>
                          <span className={`flex min-w-0 items-center justify-end gap-2 text-right text-sm ${awayCls}`}>
                            <span className="min-w-0 truncate">{away}</span>
                            {awayCode && <Flag code={awayCode} w={20} h={14} />}
                          </span>
                        </div>
                      </Link>
                    )
                  })}
                </div>

                <div className="hidden overflow-x-auto md:block">
                  <div className="min-w-[740px]">
                    <div className="flex items-center border-b border-border pb-2 pt-3 text-[11px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">
                      <span className="w-24 shrink-0">Data</span>
                      <span className="w-[230px] shrink-0">Competição · Fase</span>
                      <span className="flex-1 pl-[122px]">Placar</span>
                      <span className="w-[116px] shrink-0 text-right">Detalhe</span>
                    </div>

                    <div>
                      {data.recent_matches.map((m) => {
                        const isBiggest = biggestId !== undefined && m.match_id === biggestId && isRout(m)
                        const home = resolveSideName(m.home_team.team_id, m.home_team_name, teamA, teamB)
                        const away = resolveSideName(m.away_team.team_id, m.away_team_name, teamA, teamB)
                        const { home: hs, away: as } = m.regular_score
                        const draw = hs === as
                        const homeCls = draw
                          ? 'font-medium text-foreground'
                          : hs > as
                            ? 'font-semibold text-foreground'
                            : 'text-muted-foreground'
                        const awayCls = draw
                          ? 'font-medium text-foreground'
                          : as > hs
                            ? 'font-semibold text-foreground'
                            : 'text-muted-foreground'

                        return (
                          <Link
                            key={m.match_id}
                            to={`/matches/${m.match_id}`}
                            className="flex items-center border-b border-border py-3.5 transition-colors hover:bg-muted/50"
                          >
                            <span className="w-24 shrink-0 font-mono text-xs text-muted-foreground">
                              {fmtDateShort(matchDate(m))}
                            </span>
                            <span className="flex w-[230px] shrink-0 flex-col gap-0.5 pr-3">
                              <span className="truncate text-[13px] font-medium text-foreground">
                                {competitionName(m.competition_name)}
                              </span>
                              <span className="truncate text-xs text-muted-foreground">
                                {seasonShortLabel(m.season_name, m.competition_name)} · {stageShort({ name: m.stage_name })}
                              </span>
                            </span>
                            <span className="flex flex-1 items-center gap-2.5">
                              <span className={`w-[112px] shrink-0 truncate text-right text-sm ${homeCls}`}>
                                {home}
                              </span>
                              <span
                                className={`w-[52px] shrink-0 rounded-sm py-[3px] text-center font-mono text-sm font-bold tabular-nums ${
                                  isBiggest ? 'bg-ink text-accent' : 'bg-muted text-foreground'
                                }`}
                              >
                                {hs} – {as}
                              </span>
                              <span className={`w-[112px] shrink-0 truncate text-sm ${awayCls}`}>
                                {away}
                              </span>
                            </span>
                            <span className="flex w-[116px] shrink-0 justify-end">
                              <MatchDetailBadge match={m} isBiggestWin={isBiggest} teamA={teamA} teamB={teamB} />
                            </span>
                          </Link>
                        )
                      })}
                    </div>
                  </div>
                </div>
              </>
            )}
          </section>

          <section>
            <div className="flex flex-col gap-1 border-b-2 border-foreground pb-2.5 sm:flex-row sm:items-baseline sm:justify-between sm:gap-4">
              <h2 className="font-display-title text-2xl leading-none tracking-[-0.01em]">Por competição</h2>
              <span className="text-xs text-muted-foreground">
                {data.competitions.length}{' '}
                {data.competitions.length === 1 ? 'competição ingerida' : 'competições ingeridas'} no dataset
              </span>
            </div>

            {data.competitions.length === 0 ? (
              <p className="border-b border-border py-6 text-sm text-muted-foreground">
                Nenhuma competição encontrada para este confronto.
              </p>
            ) : (
              <>
                <div className="md:hidden">
                  {data.competitions.map((c) => {
                    const selected = competitionId === c.competition_id
                    return (
                      <button
                        key={c.competition_id}
                        type="button"
                        onClick={() => onCompetitionChange(selected ? undefined : c.competition_id)}
                        className={`flex w-full cursor-pointer flex-col gap-2 border-b border-border py-3.5 text-left transition-colors hover:bg-muted/50 ${
                          selected ? 'bg-muted/60 px-2' : ''
                        }`}
                      >
                        <span className="text-sm font-semibold text-foreground">
                          {competitionName(c.name)}
                        </span>
                        <div className="grid w-full grid-cols-5 gap-1">
                          <div className="flex min-w-0 flex-col gap-0.5">
                            <span className="text-[10px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">
                              J
                            </span>
                            <span className="font-mono text-xs font-semibold tabular-nums text-foreground">
                              {c.matches_played}
                            </span>
                          </div>
                          <div className="flex min-w-0 flex-col gap-0.5">
                            <span className="truncate text-[10px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">
                              V {codeA}
                            </span>
                            <span
                              className={`font-mono text-xs tabular-nums ${
                                c.team_a_wins > c.team_b_wins ? 'font-bold text-foreground' : 'text-foreground'
                              }`}
                            >
                              {c.team_a_wins}
                            </span>
                          </div>
                          <div className="flex min-w-0 flex-col gap-0.5">
                            <span className="text-[10px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">
                              E
                            </span>
                            <span className="font-mono text-xs tabular-nums text-muted-foreground">
                              {c.draws}
                            </span>
                          </div>
                          <div className="flex min-w-0 flex-col gap-0.5">
                            <span className="truncate text-[10px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">
                              V {codeB}
                            </span>
                            <span
                              className={`font-mono text-xs tabular-nums ${
                                c.team_b_wins > c.team_a_wins ? 'font-bold text-foreground' : 'text-foreground'
                              }`}
                            >
                              {c.team_b_wins}
                            </span>
                          </div>
                          <div className="flex min-w-0 flex-col items-end gap-0.5 text-right">
                            <span className="text-[10px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">
                              Gols
                            </span>
                            <span className="font-mono text-xs tabular-nums text-muted-foreground">
                              {c.team_a_goals}–{c.team_b_goals}
                            </span>
                          </div>
                        </div>
                      </button>
                    )
                  })}
                </div>

                <div className="hidden overflow-x-auto md:block">
                  <div className="min-w-[500px]">
                    <div className="flex items-center border-b border-border pb-2 pt-2.5 text-[11px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">
                      <span className="min-w-0 flex-1 pr-3">Competição</span>
                      <span className="w-14 shrink-0 text-right">Jogos</span>
                      <span className="w-16 shrink-0 text-right">Vit. {codeA}</span>
                      <span className="w-16 shrink-0 text-right">Emp.</span>
                      <span className="w-16 shrink-0 text-right">Vit. {codeB}</span>
                      <span className="w-[72px] shrink-0 text-right">Gols</span>
                    </div>

                    {data.competitions.map((c) => {
                      const selected = competitionId === c.competition_id
                      return (
                        <button
                          key={c.competition_id}
                          type="button"
                          onClick={() => onCompetitionChange(selected ? undefined : c.competition_id)}
                          className={`flex w-full cursor-pointer items-center border-b border-border py-3.5 text-left transition-colors hover:bg-muted/50 ${
                            selected ? 'bg-muted/60' : ''
                          }`}
                        >
                          <span className="min-w-0 flex-1 pr-3 text-sm font-semibold text-foreground">
                            {competitionName(c.name)}
                          </span>
                          <span className="w-14 shrink-0 text-right font-mono text-sm font-semibold tabular-nums text-foreground">
                            {c.matches_played}
                          </span>
                          <span
                            className={`w-16 shrink-0 text-right font-mono text-sm tabular-nums ${
                              c.team_a_wins > c.team_b_wins ? 'font-bold text-foreground' : 'text-foreground'
                            }`}
                          >
                            {c.team_a_wins}
                          </span>
                          <span className="w-16 shrink-0 text-right font-mono text-sm tabular-nums text-muted-foreground">
                            {c.draws}
                          </span>
                          <span
                            className={`w-16 shrink-0 text-right font-mono text-sm tabular-nums ${
                              c.team_b_wins > c.team_a_wins ? 'font-bold text-foreground' : 'text-foreground'
                            }`}
                          >
                            {c.team_b_wins}
                          </span>
                          <span className="w-[72px] shrink-0 text-right font-mono text-sm tabular-nums text-muted-foreground">
                            {c.team_a_goals} – {c.team_b_goals}
                          </span>
                        </button>
                      )
                    })}
                  </div>
                </div>
              </>
            )}
          </section>
        </div>

        <aside className="flex w-full min-w-0 shrink-0 flex-col gap-9 lg:w-[340px] xl:w-[416px]">
          <section className="flex flex-col gap-4">
            <div className="flex items-baseline justify-between gap-3 border-b-2 border-foreground pb-2.5">
              <h2 className="font-display-title text-2xl leading-none tracking-[-0.01em]">Maiores vitórias</h2>
              <span className="shrink-0 text-xs text-muted-foreground">Saldo de gols</span>
            </div>

            {data.biggest_win ? (
              <Link
                to={`/matches/${data.biggest_win.match_id}`}
                className="flex flex-col gap-2.5 rounded-r-md border-l-4 border-accent bg-muted px-4 py-4 transition-colors hover:bg-muted/80 sm:px-5 sm:py-[18px]"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="text-[11px] font-bold uppercase tracking-wide text-muted-foreground">
                    {isRout(data.biggest_win) ? 'Maior goleada geral' : 'Maior vitória geral'}
                  </span>
                  <span className="shrink-0 rounded-sm bg-accent px-[7px] py-0.5 font-mono text-[11px] font-bold text-accent-foreground">
                    +{scoreMargin(data.biggest_win)} {scoreMargin(data.biggest_win) === 1 ? 'gol' : 'gols'}
                  </span>
                </div>
                <div className="font-display-title break-words text-[28px] leading-8 text-foreground sm:text-[32px]">
                  {resolveSideName(data.biggest_win.home_team.team_id, data.biggest_win.home_team_name, teamA, teamB)}{' '}
                  {data.biggest_win.regular_score.home} – {data.biggest_win.regular_score.away}{' '}
                  {resolveSideName(data.biggest_win.away_team.team_id, data.biggest_win.away_team_name, teamA, teamB)}
                </div>
                <div className="text-xs text-muted-foreground">
                  {fmtDateShort(matchDate(data.biggest_win))} · {competitionName(data.biggest_win.competition_name)} ·{' '}
                  {seasonShortLabel(data.biggest_win.season_name, data.biggest_win.competition_name)} (
                  {stageShort({ name: data.biggest_win.stage_name })})
                </div>
              </Link>
            ) : (
              <div className="rounded-r-md border-l-4 border-border bg-muted px-5 py-4 text-sm text-muted-foreground">
                Nenhuma vitória registrada neste confronto.
              </div>
            )}

            <div className="flex flex-col">
              <BiggestWinRow
                label={`Maior vitória ${nameA}`}
                match={sideA.biggest_win}
                teamA={teamA}
                teamB={teamB}
              />
              <BiggestWinRow
                label={`Maior vitória ${nameB}`}
                match={sideB.biggest_win}
                teamA={teamA}
                teamB={teamB}
              />
            </div>
          </section>

          <section className="flex flex-col gap-3.5">
            <div className="flex items-baseline justify-between gap-3 border-b-2 border-foreground pb-2.5">
              <h2 className="font-display-title text-2xl leading-none tracking-[-0.01em]">Comparativo</h2>
              <span className="shrink-0 font-mono text-[11px] font-semibold text-muted-foreground">
                {codeA} · {codeB}
              </span>
            </div>

            <CompareBar label="Gols marcados" left={sideA.goals_for} right={sideB.goals_for} />
            <CompareBar label="Jogos sem sofrer gol" left={sideA.clean_sheets} right={sideB.clean_sheets} />
            <CompareBar
              label="Vitórias nos pênaltis"
              left={sideA.penalty_shootout_wins}
              right={sideB.penalty_shootout_wins}
            />
          </section>

          <section>
            <div className="flex items-baseline justify-between gap-3 border-b-2 border-foreground pb-2.5">
              <h2 className="font-display-title text-2xl leading-none tracking-[-0.01em]">Artilheiros do confronto</h2>
              <span className="shrink-0 text-[11px] font-semibold uppercase tracking-[0.06em] text-muted-foreground">Gols</span>
            </div>

            {data.top_scorers.length === 0 ? (
              <p className="border-b border-border py-6 text-sm text-muted-foreground">
                Nenhum gol registrado neste confronto.
              </p>
            ) : (
              <div>
                {data.top_scorers.map((s, idx) => {
                  const scorerCode = s.team_id === teamA.team_id ? codeA : s.team_id === teamB.team_id ? codeB : ''
                  const top = idx < 2
                  return (
                    <div key={`${s.player.player_id}-${s.team_id}`} className="flex items-center gap-2 border-b border-border py-[11px]">
                      <span className="w-6 shrink-0 font-mono text-xs text-muted-foreground">{idx + 1}</span>
                      <span className={`min-w-0 flex-1 truncate text-sm text-foreground ${top ? 'font-semibold' : 'font-medium'}`}>
                        {s.player.name || s.player.short_name}
                      </span>
                      <span className="w-10 shrink-0 text-right font-mono text-[11px] text-muted-foreground">
                        {scorerCode}
                      </span>
                      <span className={`w-9 shrink-0 text-right font-mono text-sm tabular-nums text-foreground ${top ? 'font-bold' : 'font-semibold'}`}>
                        {s.goals}
                      </span>
                    </div>
                  )
                })}
              </div>
            )}
          </section>
        </aside>
      </div>

      <TeamPickerDialog
        open={pickerSide !== null}
        onOpenChange={(o) => {
          if (!o) setPickerSide(null)
        }}
        title={pickerSide === 'a' ? 'Selecionar primeira seleção' : 'Selecionar segunda seleção'}
        currentId={pickerSide === 'a' ? teamA.team_id : teamB.team_id}
        otherId={pickerSide === 'a' ? teamB.team_id : teamA.team_id}
        gender={matchupGender}
        type={matchupType}
        ageType={matchupAgeType}
        onSelect={(id) => {
          if (pickerSide) onPickTeam(pickerSide, id)
        }}
      />
    </main>
  )
}

export default function HeadToHeadPage() {
  const { teamId: tid, opponentId: oid } = useParams()
  const [searchParams, setSearchParams] = useSearchParams()
  const navigate = useNavigate()

  const teamId = Number(tid)
  const opponentId = Number(oid)

  const rawComp = searchParams.get('competition_id')
  const parsedComp = rawComp ? Number(rawComp) : undefined
  const competitionId = parsedComp && Number.isInteger(parsedComp) && parsedComp > 0 ? parsedComp : undefined

  const limit: 5 | 10 = searchParams.get('limit') === '5' ? 5 : 10

  const h2h = useHeadToHead(teamId, opponentId, { competitionId, limit })

  const sameTeam = teamId > 0 && teamId === opponentId
  const invalidIds = !Number.isInteger(teamId) || teamId <= 0 || !Number.isInteger(opponentId) || opponentId <= 0

  if (invalidIds || sameTeam) {
    return (
      <main className="page-x py-16">
        <p className="text-base text-muted-foreground">
          {sameTeam
            ? 'Selecione duas seleções diferentes para comparar o confronto direto.'
            : 'Seleções inválidas para confronto direto.'}
        </p>
        <Link to="/" className="mt-4 inline-block text-sm font-medium underline">
          Voltar para o início
        </Link>
      </main>
    )
  }

  if (h2h.isLoading) return <HeadToHeadSkeleton />

  if (h2h.isError || !h2h.data) {
    return (
      <main className="page-x py-16">
        <p className="text-base text-muted-foreground">
          Não foi possível carregar o confronto direto entre essas seleções.
        </p>
        <Link to="/" className="mt-4 inline-block text-sm font-medium underline">
          Voltar para o início
        </Link>
      </main>
    )
  }

  const qs = searchParams.toString()
  const suffix = qs ? `?${qs}` : ''

  const handleCompetitionChange = (next?: number) => {
    const params = new URLSearchParams(searchParams)
    if (next) params.set('competition_id', String(next))
    else params.delete('competition_id')
    setSearchParams(params)
  }

  const handleLimitChange = (next: 5 | 10) => {
    const params = new URLSearchParams(searchParams)
    if (next === 10) params.delete('limit')
    else params.set('limit', String(next))
    setSearchParams(params)
  }

  const handleSwap = () => {
    navigate(`/teams/${opponentId}/head-to-head/${teamId}${suffix}`)
  }

  const handlePickTeam = (side: 'a' | 'b', nextTeamId: number) => {
    if (side === 'a') {
      if (nextTeamId === teamId) return
      if (nextTeamId === opponentId) {
        navigate(`/teams/${opponentId}/head-to-head/${teamId}${suffix}`)
        return
      }
      navigate(`/teams/${nextTeamId}/head-to-head/${opponentId}${suffix}`)
      return
    }
    if (nextTeamId === opponentId) return
    if (nextTeamId === teamId) {
      navigate(`/teams/${opponentId}/head-to-head/${teamId}${suffix}`)
      return
    }
    navigate(`/teams/${teamId}/head-to-head/${nextTeamId}${suffix}`)
  }

  return (
    <HeadToHeadContent
      data={h2h.data}
      competitionId={competitionId}
      limit={limit}
      onCompetitionChange={handleCompetitionChange}
      onLimitChange={handleLimitChange}
      onSwap={handleSwap}
      onPickTeam={handlePickTeam}
    />
  )
}
