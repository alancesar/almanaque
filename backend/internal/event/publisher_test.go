package event

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	domainevent "fifa-dataset/pkg/event"
	"fifa-dataset/pkg/football"

	"github.com/ThreeDotsLabs/watermill/message"
)

type (
	fakeMessagePublisher struct {
		topics   []string
		payloads [][]byte
		metadata []message.Metadata
	}
)

func (f *fakeMessagePublisher) Publish(topic string, messages ...*message.Message) error {
	for _, msg := range messages {
		f.topics = append(f.topics, topic)
		f.payloads = append(f.payloads, msg.Payload)
		f.metadata = append(f.metadata, msg.Metadata)
	}

	return nil
}

func (f *fakeMessagePublisher) Close() error { return nil }

func TestPublisher_SeasonChain(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 255711, CompetitionID: 17}

	tests := []struct {
		wantType domainevent.Type
		publish  func(p *Publisher) error
	}{
		{domainevent.SeasonSaved, func(p *Publisher) error { return p.PublishSeasonSaved(context.Background(), season) }},
		{domainevent.StagesFetched, func(p *Publisher) error { return p.PublishStagesFetched(context.Background(), season) }},
		{domainevent.GroupsFetched, func(p *Publisher) error { return p.PublishGroupsFetched(context.Background(), season) }},
		{domainevent.StadiumsFetched, func(p *Publisher) error { return p.PublishStadiumsFetched(context.Background(), season) }},
		{domainevent.SquadsFetched, func(p *Publisher) error { return p.PublishSquadsFetched(context.Background(), season) }},
		{domainevent.MatchesFetched, func(p *Publisher) error { return p.PublishMatchesFetched(context.Background(), season) }},
	}

	for _, tt := range tests {
		t.Run(string(tt.wantType), func(t *testing.T) {
			t.Parallel()

			fake := &fakeMessagePublisher{}

			if err := tt.publish(NewPublisher(fake)); err != nil {
				t.Fatal(err)
			}

			if len(fake.topics) != 1 || fake.topics[0] != string(tt.wantType) {
				t.Fatalf("topics = %v, want [%s]", fake.topics, tt.wantType)
			}

			var evt domainevent.Season
			if err := json.Unmarshal(fake.payloads[0], &evt); err != nil {
				t.Fatal(err)
			}
			if evt.Type != tt.wantType {
				t.Errorf("envelope type = %s, want %s", evt.Type, tt.wantType)
			}
			if !reflect.DeepEqual(evt.Payload, season) {
				t.Errorf("envelope payload = %+v, want %+v", evt.Payload, season)
			}
		})
	}
}

func TestPublisher_PublishMatchSaved(t *testing.T) {
	t.Parallel()

	match := football.Match{MatchKey: football.MatchKey{MatchID: 400128145}}
	fake := &fakeMessagePublisher{}

	if err := NewPublisher(fake).PublishMatchSaved(context.Background(), match); err != nil {
		t.Fatal(err)
	}

	if len(fake.topics) != 1 || fake.topics[0] != string(domainevent.MatchSaved) {
		t.Fatalf("topics = %v, want [%s]", fake.topics, domainevent.MatchSaved)
	}

	var evt domainevent.Match
	if err := json.Unmarshal(fake.payloads[0], &evt); err != nil {
		t.Fatal(err)
	}
	if evt.Type != domainevent.MatchSaved {
		t.Errorf("envelope type = %s, want %s", evt.Type, domainevent.MatchSaved)
	}
	if evt.Payload.MatchID != match.MatchID {
		t.Errorf("envelope payload MatchID = %d, want %d", evt.Payload.MatchID, match.MatchID)
	}
}

func TestPublisher_PublishIngestionRequested(t *testing.T) {
	t.Parallel()

	fake := &fakeMessagePublisher{}

	if err := NewPublisher(fake).PublishIngestionRequested(t.Context(), 9, 103); err != nil {
		t.Fatal(err)
	}

	if len(fake.topics) != 1 || fake.topics[0] != string(domainevent.IngestionRequested) {
		t.Fatalf("topics = %v, want [%s]", fake.topics, domainevent.IngestionRequested)
	}

	var evt domainevent.Competition
	if err := json.Unmarshal(fake.payloads[0], &evt); err != nil {
		t.Fatal(err)
	}
	if evt.Type != domainevent.IngestionRequested {
		t.Errorf("envelope type = %s, want %s", evt.Type, domainevent.IngestionRequested)
	}
	if evt.Payload.RunID != 9 {
		t.Errorf("envelope payload RunID = %d, want 9", evt.Payload.RunID)
	}
	if evt.Payload.CompetitionID != 103 {
		t.Errorf("envelope payload CompetitionID = %d, want 103", evt.Payload.CompetitionID)
	}
}

func TestPublisher_CarriesRunInMetadata(t *testing.T) {
	t.Parallel()

	season := football.Season{SeasonID: 255711, CompetitionID: 17}

	t.Run("season events carry the season and the run of the context", func(t *testing.T) {
		t.Parallel()

		fake := &fakeMessagePublisher{}
		ctx := domainevent.WithRunID(t.Context(), 9)

		if err := NewPublisher(fake).PublishStagesFetched(ctx, season); err != nil {
			t.Fatal(err)
		}

		if got := fake.metadata[0].Get(MetadataRunID); got != "9" {
			t.Errorf("run_id = %q, want 9", got)
		}

		if got := fake.metadata[0].Get(MetadataSeasonID); got != "255711" {
			t.Errorf("season_id = %q, want 255711", got)
		}
	})

	t.Run("a context without a run leaves the run out", func(t *testing.T) {
		t.Parallel()

		fake := &fakeMessagePublisher{}

		if err := NewPublisher(fake).PublishStagesFetched(t.Context(), season); err != nil {
			t.Fatal(err)
		}

		if got := fake.metadata[0].Get(MetadataRunID); got != "" {
			t.Errorf("run_id = %q, want none", got)
		}
	})
}
