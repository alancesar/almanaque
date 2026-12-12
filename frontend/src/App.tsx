import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { BrowserRouter, Route, Routes } from 'react-router-dom'
import { Layout } from '@/components/Layout'
import { TooltipProvider } from '@/components/ui/tooltip'
import Home from '@/pages/Home'
import Competition from '@/pages/Competition'
import Editions from '@/pages/Editions'
import SeasonOverview from '@/pages/SeasonOverview'
import SeasonMatches from '@/pages/SeasonMatches'
import SeasonGroups from '@/pages/SeasonGroups'
import SeasonKnockout from '@/pages/SeasonKnockout'
import SeasonTeams from '@/pages/SeasonTeams'
import SeasonStadiums from '@/pages/SeasonStadiums'
import Stadium from '@/pages/Stadium'
import SeasonTopScorers from '@/pages/SeasonTopScorers'
import MatchPage from '@/pages/Match'
import Teams from '@/pages/Teams'
import TeamHistoryPage from '@/pages/TeamHistory'
import TeamSeason from '@/pages/TeamSeason'
import Players from '@/pages/Players'
import PlayerPage from '@/pages/Player'
import HeadToHeadPage from '@/pages/HeadToHead'

const queryClient = new QueryClient({
  defaultOptions: { queries: { staleTime: 5 * 60_000, retry: 1, refetchOnWindowFocus: false } },
})

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <TooltipProvider>
        <BrowserRouter>
          <Routes>
            <Route element={<Layout />}>
              <Route index element={<Home />} />
              <Route path="editions" element={<Editions />} />
              <Route path="competitions/:competitionId" element={<Competition />} />
              <Route path="seasons/:seasonId" element={<SeasonOverview />} />
              <Route path="seasons/:seasonId/matches" element={<SeasonMatches />} />
              <Route path="seasons/:seasonId/groups" element={<SeasonGroups />} />
              <Route path="seasons/:seasonId/knockout" element={<SeasonKnockout />} />
              <Route path="seasons/:seasonId/teams" element={<SeasonTeams />} />
              <Route path="seasons/:seasonId/stadiums" element={<SeasonStadiums />} />
              <Route path="seasons/:seasonId/top-scorers" element={<SeasonTopScorers />} />
              <Route path="seasons/:seasonId/teams/:teamId" element={<TeamSeason />} />
              <Route path="teams" element={<Teams />} />
              <Route path="teams/:teamId" element={<TeamHistoryPage />} />
              <Route path="teams/:teamId/head-to-head/:opponentId" element={<HeadToHeadPage />} />
              <Route path="players" element={<Players />} />
              <Route path="players/:playerId" element={<PlayerPage />} />
              <Route path="stadiums/:stadiumId" element={<Stadium />} />
              <Route path="matches/:matchId" element={<MatchPage />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </TooltipProvider>
    </QueryClientProvider>
  )
}
