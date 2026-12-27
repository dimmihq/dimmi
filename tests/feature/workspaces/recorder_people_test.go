package workspaces_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/jobs"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/tests"
)

func TestSyncRecorderPeople(t *testing.T) {
	t.Parallel()

	t.Run("the round tells the recorder who the users are and when they signed up", func(t *testing.T) {
		t.Parallel()
		f := newFakeRecorder(t, fhttp.StatusAccepted)
		tc := recordingOn(t, f)
		ws := tc.Workspace.Workspace
		owner := tc.Workspace.Owner
		exec(t, tc, `UPDATE users SET created_at = '2026-11-30T10:00:00Z'`)

		push(tc, jobs.SyncRecorderPeopleArgs{})

		tc.Table("river_job").AssertCount(1, testkit.Row{"kind": "sync_recorder_people", "state": "completed"})

		calls := f.received()
		require.Len(t, calls, 1)
		assert.Equal(t, fhttp.MethodPost, calls[0].Method)
		assert.Equal(t, "/api/v1/projects/proj_1/people", calls[0].Path)
		assert.Equal(t, "Bearer km_sec_test", calls[0].Authorization)

		workspaceID := models.PublicID(models.PrefixWorkspace, ws.ID)
		userID := models.PublicID(models.PrefixUser, owner.UserID)
		people, _ := calls[0].Body["people"].([]any)
		require.Len(t, people, 1)
		person, _ := people[0].(map[string]any)
		assert.Equal(t, workspaceID+":"+userID, person["id"])
		assert.InDelta(t, 1796032800000, person["signedUpAt"], 0)
		traits, _ := person["traits"].(map[string]any)
		assert.Equal(t, userID, traits["userId"])
		assert.Equal(t, workspaceID, traits["workspaceId"])
		assert.Equal(t, ws.Name, traits["workspaceName"])

		sent, err := json.Marshal(calls[0].Body)
		require.NoError(t, err)
		assert.NotContains(t, string(sent), "@")
	})

	t.Run("a recorder that refuses fails the round", func(t *testing.T) {
		t.Parallel()
		f := newFakeRecorder(t, fhttp.StatusNotFound)
		tc := recordingOn(t, f)

		push(tc, jobs.SyncRecorderPeopleArgs{})

		tc.Table("river_job").AssertCount(0, testkit.Row{"kind": "sync_recorder_people", "state": "completed"})
		assert.Len(t, f.received(), 1)
	})

	t.Run("a server without a recorder tells no one", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)

		push(tc, jobs.SyncRecorderPeopleArgs{})

		tc.Table("river_job").AssertCount(1, testkit.Row{"kind": "sync_recorder_people", "state": "completed"})
	})
}
