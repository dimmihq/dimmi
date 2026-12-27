package operator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/config"
	"github.com/dimmihq/dimmi/tests"
)

func TestOperatorReports(t *testing.T) {
	t.Parallel()

	/*
		answered asks one question and returns where its answer and the
		question are reported.
	*/
	answered := func(k *desk) (answer, question string) {
		thread := k.thread("")
		k.llm.Script(reply("Refunds take a year."))
		k.ask(thread, "How long do refunds take?").AssertOK()
		shown := k.d.Owner.GetJSON("/api/v1/operator/threads/" + thread).AssertOK()
		path := func(at string) string {
			message := shown.String("data.messages." + at + ".id")
			return "/api/v1/operator/threads/" + thread + "/messages/" + message + "/reports"
		}
		return path("1"), path("0")
	}
	report := testkit.JSON{"reason": "wrong", "details": "It takes five days."}

	t.Run("mails the answer to the address the server set, and a reply reaches the reporter", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t, tests.WithEnv("DIMMI_AI__REPORTS_TO=reports@example.com"))
		mail := k.d.TC.Mail()
		answer, _ := answered(k)

		k.d.Owner.PostJSON(answer, report).AssertNoContent()
		k.d.TC.Drain()

		require.Len(t, mail.Sent(), 1)
		sent := mail.Sent()[0].Message
		assert.Equal(t, "reports@example.com", sent.To[0].Email)
		assert.NotEmpty(t, sent.ReplyTo.Email)
		assert.Contains(t, sent.HTML, "Refunds take a year.")
		assert.Contains(t, sent.HTML, "It takes five days.")
		assert.NotContains(t, sent.HTML, "How long do refunds take?")
	})

	t.Run("without an address, tells dimmi on the cloud and the workspace's owners elsewhere", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		mail := k.d.TC.Mail()
		answer, _ := answered(k)

		k.d.Owner.PostJSON(answer, testkit.JSON{"reason": "offensive"}).AssertNoContent()
		k.d.TC.Drain()

		require.Len(t, mail.Sent(), 1)
		dimmi := mail.Sent()[0].Message.To[0].Email == "support@trydimmi.com"
		assert.Equal(t, config.BuiltEdition == config.EditionCloud, dimmi)
	})

	t.Run("refuses a question, a teammate's private answer and an unknown reason", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		answer, question := answered(k)
		other, _ := k.d.Join(t, enums.RoleAdmin)

		k.d.Owner.PostJSON(question, report).AssertStatus(fhttp.StatusNotFound)
		other.PostJSON(answer, report).AssertStatus(fhttp.StatusNotFound)
		k.d.Owner.PostJSON(answer, testkit.JSON{"reason": "boring"}).AssertStatus(fhttp.StatusUnprocessableEntity)
	})
}
