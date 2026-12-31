package stadium

import "context"

type (
	// PhotoReader says whether the photo of a stadium was downloaded.
	PhotoReader interface {
		HasStadiumPhoto(ctx context.Context, stadiumID uint) (bool, error)
	}

	// HasPhoto says whether the photo of a stadium can be shown.
	HasPhoto struct {
		r PhotoReader
	}
)

// NewHasPhoto wires a HasPhoto from its repository.
func NewHasPhoto(r PhotoReader) *HasPhoto {
	return &HasPhoto{r: r}
}

// Execute reports whether the stadium's photo was downloaded. It is false while the
// file on disk is of a photo the stadium no longer has.
func (uc HasPhoto) Execute(ctx context.Context, stadiumID uint) (bool, error) {
	return uc.r.HasStadiumPhoto(ctx, stadiumID)
}
