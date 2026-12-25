package operator

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/ids"
)

/*
TestStatementsOf lists what can be checked and leaves the rest out.
*/
func TestStatementsOf(t *testing.T) {
	body := "Open **Exports** and pick a format. It is quick! Files expire after 7 days.\n\n## 3 ways to export\n\n" +
		"1. We love lists.\n2. Click **Save**.\n\n| Plan | Limit |\n| --- | --- |\n| Free | 5 files |\n\n" +
		"See [the guide](https://example.com/2024/guide).\n\n```\nlimit = 10\n```\n"

	require.Equal(t, []string{
		"Open **Exports** and pick a format.", "Files expire after 7 days.", "Click **Save**.", "| Free | 5 files |",
	}, statementsOf(body))
}

/*
TestUnbacked reads amounts in another unit, and names the number a quote
does not give.
*/
func TestUnbacked(t *testing.T) {
	require.Empty(t, unbacked("Warns 15 minutes before.", []string{"DefaultWarning = 900"}))
	require.Empty(t, unbacked("Up to 5,000 files, within 1 minute.", []string{"maxFiles = 5_000"}))
	require.Empty(t, unbacked("Commas like `1,250` parse as `1250`.", []string{"strings.ReplaceAll(value)"}))
	require.Equal(t, []string{"48"}, unbacked("Fails after 48 hours.", []string{"gives up 72 hours after"}))
}

/*
TestAnswersAddUp is that answers sent again keep what was said before.
*/
func TestAnswersAddUp(t *testing.T) {
	t.Parallel()

	v := &evidence{}
	id := ids.UUID{1}
	v.answered(id, []answer{
		{Statement: 1, Answer: statementHolds, Proof: quotes{"limit = 5"}},
		{Statement: 2, Answer: statementWrong, Proof: quotes{"Check"}, ShouldSay: "Click it."},
		{Statement: 3, Answer: statementWrong, Proof: quotes{"later"}, ShouldSay: "Later."},
	})

	all := v.answered(id, []answer{
		{Statement: 2, Answer: statementWrong, Proof: quotes{"Check now</Action>"}},
		{Statement: 3, Answer: statementNotShown},
	})

	require.Equal(t, map[int]answer{
		1: {Statement: 1, Answer: statementHolds, Proof: quotes{"limit = 5"}},
		2: {Statement: 2, Answer: statementWrong, Proof: quotes{"Check now</Action>"}, ShouldSay: "Click it."},
		3: {Statement: 3, Answer: statementNotShown},
	}, all)
}
