package usecase

import (
	"context"
	"fmt"

	"almanaque/pkg/football"
)

type (
	// SubstitutionReviewLister is what ListSubstitutionReviews reads.
	SubstitutionReviewLister interface {
		ListSubstitutionReviews(ctx context.Context) ([]football.SubstitutionReview, error)
	}

	// SubstitutionReviewResolver is what ResolveSubstitutionReview writes.
	SubstitutionReviewResolver interface {
		ResolveSubstitutionReview(ctx context.Context, matchID, teamID, sequence, playerID uint) error
	}

	// ListSubstitutionReviews lists the substitutions FIFA sent without one of
	// their players, each with the squad players that can fill the gap.
	ListSubstitutionReviews struct {
		r SubstitutionReviewLister
	}

	// ResolveSubstitutionReview names the missing player of a substitution in
	// review and stores the substitution.
	ResolveSubstitutionReview struct {
		r SubstitutionReviewResolver
	}
)

// NewListSubstitutionReviews wires a ListSubstitutionReviews from its
// repository.
func NewListSubstitutionReviews(r SubstitutionReviewLister) *ListSubstitutionReviews {
	return &ListSubstitutionReviews{r: r}
}

// NewResolveSubstitutionReview wires a ResolveSubstitutionReview from its
// repository.
func NewResolveSubstitutionReview(r SubstitutionReviewResolver) *ResolveSubstitutionReview {
	return &ResolveSubstitutionReview{r: r}
}

// Execute returns the pending reviews, an empty slice when there are none.
func (uc ListSubstitutionReviews) Execute(ctx context.Context) ([]football.SubstitutionReview, error) {
	reviews, err := uc.r.ListSubstitutionReviews(ctx)
	if err != nil {
		return nil, err
	}

	if reviews == nil {
		reviews = []football.SubstitutionReview{}
	}

	return reviews, nil
}

// Execute stores playerID as the missing player of the review identified by
// matchID, teamID and sequence. Zero IDs return an error wrapping
// football.ErrInvalidInput, a review that does not exist one wrapping
// football.ErrRecordNotFound, and a player outside the review's candidates one
// wrapping football.ErrInvalidInput.
func (uc ResolveSubstitutionReview) Execute(ctx context.Context, matchID, teamID, sequence, playerID uint) error {
	if matchID == 0 || teamID == 0 || playerID == 0 {
		return fmt.Errorf("%w: match, team and player IDs are required", football.ErrInvalidInput)
	}

	return uc.r.ResolveSubstitutionReview(ctx, matchID, teamID, sequence, playerID)
}
