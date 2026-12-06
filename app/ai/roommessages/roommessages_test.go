package roommessages

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/ai/aidecision"
)

/*
service answers every choice with one result and keeps what it was
asked.
*/
type service struct {
	chosen aidecision.Chosen
	err    error
	asked  []aidecision.Choice
}

func (s *service) Choose(_ context.Context, c aidecision.Choice) (aidecision.Chosen, error) {
	s.asked = append(s.asked, c)

	return s.chosen, s.err
}

func (s *service) Extract(context.Context, aidecision.Extraction) (aidecision.Extracted, error) {
	return aidecision.Extracted{}, nil
}

/*
TestDecide holds the room's decision to one choice of the decision
service: a path per open conversation plus a new one, none read as
chatter, and a workspace without a model told apart from a failure.
*/
func TestDecide(t *testing.T) {
	t.Parallel()

	in := channels.DecideInput{
		Text: "forgot to say, it's the EU account",
		Open: []channels.OpenConversation{
			{Opening: "CSV export fails with error 500", SameAuthor: true},
			{Opening: "How do I add an admin?"},
		},
	}

	cases := []struct {
		name        string
		chosen      aidecision.Chosen
		sensitivity string
		want        channels.Decision
	}{
		{
			name: "a continuation", chosen: aidecision.Chosen{OptionID: "continues_2"},
			want: channels.Decision{Kind: channels.DecisionContinues, Continues: 2},
		},
		{name: "a new request", chosen: aidecision.Chosen{OptionID: "new"}, want: channels.Decision{Kind: "new"}},
		{
			name: "none is chatter", chosen: aidecision.Chosen{Confidence: aidecision.ConfidenceMedium},
			want: channels.Decision{Kind: channels.DecisionChatter},
		},
		{
			name: "an eager room opens what the model is unsure needs nothing", sensitivity: "aggressive",
			chosen: aidecision.Chosen{Confidence: aidecision.ConfidenceMedium},
			want:   channels.Decision{Kind: channels.DecisionNew},
		},
		{
			name: "an eager room leaves plain chatter", sensitivity: "aggressive",
			chosen: aidecision.Chosen{Confidence: aidecision.ConfidenceHigh},
			want:   channels.Decision{Kind: channels.DecisionChatter},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			s := &service{chosen: c.chosen}
			ask := in
			ask.Sensitivity = c.sensitivity

			got, err := (&Decider{Decisions: s}).Decide(t.Context(), ask)
			require.NoError(t, err)
			assert.Equal(t, c.want, got)

			require.Len(t, s.asked, 1)
			assert.Contains(t, s.asked[0].Context, "[1] (started by the same author) CSV export fails")
			ids := make([]string, 0, len(s.asked[0].Options))
			for _, o := range s.asked[0].Options {
				ids = append(ids, o.ID)
			}
			assert.Equal(t, []string{"new", "continues_1", "continues_2"}, ids)
		})
	}

	t.Run("a workspace without a model gets no verdict", func(t *testing.T) {
		t.Parallel()

		s := &service{err: fmt.Errorf("%w: %w", aidecision.ErrUnavailable, aidecision.ErrNoModel)}

		_, err := (&Decider{Decisions: s}).Decide(t.Context(), in)
		require.ErrorIs(t, err, channels.ErrNoVerdict)
	})

	t.Run("a failure is not mistaken for a workspace without a model", func(t *testing.T) {
		t.Parallel()

		s := &service{err: fmt.Errorf("%w: %w", aidecision.ErrUnavailable, errors.New("timeout"))}

		_, err := (&Decider{Decisions: s}).Decide(t.Context(), in)
		require.Error(t, err)
		assert.NotErrorIs(t, err, channels.ErrNoVerdict)
	})
}
