package usecase

import (
	"context"
	"errors"
	"testing"

	"almanaque/pkg/football"
)

type (
	fakeReviewResolver struct {
		called bool
	}
)

func (f *fakeReviewResolver) ResolveSubstitutionReview(context.Context, uint, uint, uint, uint) error {
	f.called = true

	return nil
}

func TestResolveSubstitutionReview_RejectsZeroIDs(t *testing.T) {
	t.Parallel()

	for _, ids := range [][4]uint{{0, 2, 0, 4}, {1, 0, 0, 4}, {1, 2, 0, 0}} {
		resolver := &fakeReviewResolver{}

		err := NewResolveSubstitutionReview(resolver).Execute(context.Background(), ids[0], ids[1], ids[2], ids[3])
		if !errors.Is(err, football.ErrInvalidInput) || resolver.called {
			t.Errorf("ids %v: err = %v, called = %v, want ErrInvalidInput and no write", ids, err, resolver.called)
		}
	}
}
