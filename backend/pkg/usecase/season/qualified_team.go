package season

import (
	"context"

	"almanaque/pkg/football"
	"almanaque/pkg/usecase/team"
)

type (
	// QualifiedTeamClient fetches a season's qualified teams, and the teams
	// themselves, from the FIFA API.
	QualifiedTeamClient interface {
		team.Client
		GetQualifiedTeams(ctx context.Context, seasonID uint) ([]football.QualifiedTeam, error)
	}

	// QualifiedTeamRepository saves the teams and their place in a season.
	QualifiedTeamRepository interface {
		team.Repository
		SaveSeasonQualifiedTeams(ctx context.Context, seasonID uint, teamIDs []uint) error
	}

	// FetchQualifiedTeams saves the teams FIFA lists as qualified for a season,
	// the ones a fixture does not name yet.
	FetchQualifiedTeams struct {
		c QualifiedTeamClient
		r QualifiedTeamRepository
	}
)

// NewFetchQualifiedTeams wires a FetchQualifiedTeams from its client and
// repository.
func NewFetchQualifiedTeams(c QualifiedTeamClient, r QualifiedTeamRepository) *FetchQualifiedTeams {
	return &FetchQualifiedTeams{
		c: c,
		r: r,
	}
}

// Execute stores every team the season lists as qualified (fetching the ones
// not stored yet) and links them to the season. A season FIFA has no list for
// stores nothing, and running it again only adds the teams that qualified since.
func (uc FetchQualifiedTeams) Execute(ctx context.Context, s football.Season) error {
	qualified, err := uc.c.GetQualifiedTeams(ctx, s.SeasonID)
	if err != nil {
		return err
	}

	teamIDs := make([]uint, 0, len(qualified))

	for _, q := range qualified {
		if q.TeamID == 0 {
			continue
		}

		if err := team.EnsureTeam(ctx, uc.c, uc.r, q.TeamID); err != nil {
			return err
		}

		teamIDs = append(teamIDs, q.TeamID)
	}

	return uc.r.SaveSeasonQualifiedTeams(ctx, s.SeasonID, teamIDs)
}
