package verdicts

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/actions/channels"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/decision/fake"
)

/*
TestRoomMessagesByDecisionModel holds the room's decision to the
decision model when the install has one: one option per open
conversation, the room's messages as untrusted state, and each answer
read back as the room's decision.
*/
func TestRoomMessagesByDecisionModel(t *testing.T) {
	t.Parallel()

	in := channels.DecideInput{
		Text: "forgot to say, it's the EU account",
		Open: []channels.OpenConversation{
			{Opening: "CSV export fails with error 500", SameAuthor: true},
			{Opening: "How do I add an admin?"},
		},
	}

	answer := func(choice string) fake.Step {
		return fake.Step{Answers: map[string]contracts.DecisionAnswer{
			roomQuestion: {Type: contracts.DecisionChoice, Choice: choice, Confidence: 0.9},
		}}
	}

	cases := []struct {
		choice string
		want   channels.Decision
	}{
		{choice: "continues_1", want: channels.Decision{Kind: channels.DecisionContinues, Continues: 1}},
		{choice: "new", want: channels.Decision{Kind: channels.DecisionNew}},
		{choice: "chatter", want: channels.Decision{Kind: channels.DecisionChatter}},
	}
	for _, c := range cases {
		t.Run(c.choice, func(t *testing.T) {
			t.Parallel()

			decider, err := fake.New("testing")
			require.NoError(t, err)
			decider.Script(answer(c.choice))

			got, err := (&RoomMessages{Decision: decider}).Decide(context.Background(), in)
			require.NoError(t, err)
			assert.Equal(t, c.want, got)

			sent := decider.Sent()
			require.Len(t, sent, 1)
			assert.Contains(t, sent[0].State, "<untrusted>")
			assert.Contains(t, sent[0].State, "[1] (started by the same author) CSV export fails")
			assert.ElementsMatch(t, []string{"chatter", "new", "continues_1", "continues_2"},
				keys(sent[0].Questions[roomQuestion].Choices))
		})
	}

	t.Run("an option that is not offered is no decision", func(t *testing.T) {
		t.Parallel()

		decider, err := fake.New("testing")
		require.NoError(t, err)
		decider.Script(answer("maybe"))

		_, err = (&RoomMessages{Decision: decider}).Decide(context.Background(), in)
		require.ErrorIs(t, err, ErrNoDecision)
	})

	t.Run("a failing decision model is an error the room retries", func(t *testing.T) {
		t.Parallel()

		decider, err := fake.New("testing")
		require.NoError(t, err)
		decider.Script(fake.Step{Err: errors.New("unavailable")})

		_, err = (&RoomMessages{Decision: decider}).Decide(context.Background(), in)
		require.Error(t, err)
		assert.NotErrorIs(t, err, channels.ErrNoVerdict)
	})
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}

	return out
}
