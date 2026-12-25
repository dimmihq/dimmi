package recorder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
longPage has a button in the upper part, one where captions go, one at the
very end, and one in a menu, which must not make the page move.
*/
const longPage = `<!doctype html><title>Long</title><body style="margin:0;height:2400px">
<button style="position:absolute;top:100px;left:80px">Top</button>
<button style="position:absolute;top:660px;left:80px">Save</button>
<button style="position:absolute;top:2370px;left:80px">Send</button>
<div role="menu" style="position:absolute;top:900px;left:300px"><button role="menuitem">Copy</button></div>`

func TestWhatIsClickedIsScrolledAboveTheCaptions(t *testing.T) {
	t.Parallel()

	client := machine(t)
	id := "0197a000-0000-7000-8000-000000000003"

	defer func() { _ = client.Delete(t.Context(), id) }()

	page := testkit.Serve(t, fhttp.HandlerFunc(func(w fhttp.ResponseWriter, _ *fhttp.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(longPage))
	}))
	click := func(role, name string) film.Step {
		return film.Step{Do: film.DoClick, Target: &browser.Target{Role: role, Name: name}}
	}

	take, err := client.Film(t.Context(), id, film.Shoot{
		Start: page, Hosts: []string{"127.0.0.1"}, Changes: true,
		Steps: []film.Step{
			click("button", "Top"), click("button", "Save"), click("menuitem", "Copy"), click("button", "Send"),
		},
	})
	require.NoError(t, err)
	require.Len(t, take.Acts, 4)

	assert.Nil(t, take.Acts[0].Raised, "what is in the upper part stays")
	assert.Nil(t, take.Acts[2].Raised, "a menu stays where it is")

	send := take.Acts[3]
	require.NotNil(t, send.Raised)
	assert.Less(t, send.Box.Y+send.Box.Height, float64(film.LowFrom), "the end of a page comes up too")

	save := take.Acts[1]
	require.NotNil(t, save.Raised)
	assert.Less(t, save.Box.Y+save.Box.Height, float64(film.LowFrom))
	assert.True(t, save.Raising.Before(save.Raised.At) && !save.From.Before(save.Raised.At), "it is scrolled first")
}
