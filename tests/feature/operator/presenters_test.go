package operator_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/models"
)

const (
	presentersPath = "/api/v1/video-presenters"
	greyWoman      = "A woman in her forties with short grey hair"
)

/*
studio draws, dresses and films presenters without a model. Fails is what
drawing ends with.
*/
type studio struct {
	fails   error
	drew    []string
	dressed []presenter.Dressing
	said    []presenter.Saying
}

func (s *studio) Draw(_ context.Context, _ presenter.Access, who string, versions int) (presenter.Drawn, error) {
	s.drew = append(s.drew, who)
	if s.fails != nil {
		return presenter.Drawn{}, s.fails
	}
	out := presenter.Drawn{CostMicros: 130_000}
	for n := range versions {
		out.Pictures = append(out.Pictures, fmt.Appendf(nil, "picture %d", n))
	}
	return out, nil
}

func (s *studio) Dress(_ context.Context, _ presenter.Access, in presenter.Dressing) (presenter.Drawn, error) {
	s.dressed = append(s.dressed, in)
	return presenter.Drawn{Pictures: [][]byte{[]byte("dressed")}, CostMicros: 40_000}, nil
}

func (s *studio) Say(_ context.Context, _ presenter.Access, in presenter.Saying) (presenter.Clip, error) {
	s.said = append(s.said, in)
	return presenter.Clip{Video: []byte("clip"), Line: in.Spoken.Line, CostMicros: 480_000}, nil
}

/*
withPresenters lets the desk put people on camera.
*/
func (k *desk) withPresenters() *studio {
	k.t.Helper()
	s := &studio{}
	key := presenter.Access{Service: presenter.OpenRouter, Key: "k"}
	v := k.d.TC.App.Actions.OperatorAgent.Engine.Services.Videos
	v.Painter, v.Animator, v.Keys = s, s, &videos.InstalledKeys{Picture: key, Clip: key}
	/* Drawing is a job; the test runs it itself. */
	v.Presenters.Push = func(context.Context, *database.Tx, ids.UUID, ids.UUID) error { return nil }
	return s
}

/*
draw does the job of the last presenter that was described.
*/
func (k *desk) draw(public string) {
	k.t.Helper()
	id, err := k.d.TC.App.IDs.Decode(string(models.PrefixVideoPresenter), public)
	require.NoError(k.t, err)
	k.d.TC.InWorkspace(func(ctx context.Context) error {
		return k.d.TC.App.Actions.OperatorAgent.Engine.DrawPresenter(ctx, k.d.TC.Workspace.Workspace.ID, id)
	})
}

func TestVideoPresenters(t *testing.T) {
	t.Parallel()

	t.Run("draws a described person, bills it, and presents once one picture is chosen", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		s := k.withPresenters()
		owner := k.d.Owner

		id := owner.PostJSON(presentersPath, testkit.JSON{"description": greyWoman}).
			AssertCreated().AssertJSONPath("data.status", "drawing").String("data.id")
		owner.PostJSON(presentersPath, testkit.JSON{"description": "Another person altogether"}).AssertStatus(409)
		owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter": id}).AssertStatus(422)
		k.draw(id)

		owner.GetJSON(presentersPath).AssertOK().AssertJSONPath("data.0.status", "choosing").
			AssertJSONPath("data.0.pictures", 4)
		assert.Equal(t, []string{greyWoman}, s.drew)
		assert.Equal(t, 130_000, k.count("SELECT sum(cost_micros) FROM ai_run_steps "+
			"WHERE provider LIKE 'presenter:%'"))
		assert.Equal(t, "picture 2", string(owner.GetJSON(presentersPath+"/"+id+"/pictures/2").AssertOK().Body))
		owner.GetJSON(presentersPath + "/" + id + "/pictures/4").AssertNotFound()

		owner.PatchJSON(presentersPath+"/"+id, testkit.JSON{"picture": 7, "name": "Nora"}).AssertStatus(422)
		owner.PatchJSON(presentersPath+"/"+id, testkit.JSON{"picture": 2, "name": "Nora"}).AssertOK().
			AssertJSONPath("data.status", "ready").AssertJSONPath("data.picture", 2)
		owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter": id, "presenter_place": "office"}).
			AssertOK().
			AssertJSONPath("data.presenter", id).AssertJSONPath("data.presenter_place", "office")

		owner.Delete(presentersPath + "/" + id).AssertNoContent()
		owner.GetJSON("/api/v1/video-settings").AssertOK().AssertJSONPath("data.presenter", "")
	})

	t.Run("says why a person could not be drawn", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.withPresenters().fails = presenter.ErrRefused
		id := k.d.Owner.PostJSON(presentersPath, testkit.JSON{"description": "Exactly like a famous actor"}).
			AssertCreated().String("data.id")
		k.draw(id)

		res := k.d.Owner.GetJSON(presentersPath).AssertOK().AssertJSONPath("data.0.status", "failed")
		assert.Contains(t, res.String("data.0.failure"), "Leave out names of real people")
		k.d.Owner.PatchJSON(presentersPath+"/"+id, testkit.JSON{"picture": 0, "name": "Al"}).AssertStatus(409)
	})

	t.Run("offers the ready-made presenters and refuses one there is not", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.withPresenters()
		res := k.d.Owner.GetJSON("/api/v1/video-settings").AssertOK().AssertJSONPath("presenters_available", true)
		assert.Equal(t, "maya", res.String("options.presenters.0.key"))
		k.d.Owner.GetJSON(presentersPath + "/maya/pictures/0").AssertOK()
		k.d.Owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter": "maya"}).AssertOK()
		k.d.Owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter": "kenji"}).AssertStatus(422)
		k.d.Owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenter_place": "moon"}).AssertStatus(422)
	})

	t.Run("needs keys for pictures and clips, and somebody who may change settings", func(t *testing.T) {
		t.Parallel()
		k := newDesk(t)
		k.d.TC.App.Actions.OperatorAgent.Engine.Services.Videos.Keys = &videos.InstalledKeys{}
		k.d.Owner.GetJSON("/api/v1/video-settings").AssertOK().AssertJSONPath("presenters_available", false)
		k.d.Owner.PostJSON(presentersPath, testkit.JSON{"description": "A man with a red beard"}).AssertStatus(409)

		k.withPresenters()
		member, _ := k.d.Join(t, enums.RoleMember)
		member.PostJSON(presentersPath, testkit.JSON{"description": "A man with a red beard"}).AssertForbidden()
	})
}
