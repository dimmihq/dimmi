/*
|--------------------------------------------------------------------------
| Sync Recorder People
|--------------------------------------------------------------------------
|
| The session recorder counts users and sign-ups, but a browser only
| tells it about people who open the dashboard and let its script run.
| Every hour this round sends it the whole list, so the count is right
| and every sign-up has its date: a member's public ids, their role, how
| they joined and when they made their account, with the workspace's id
| and name. Never a person's name or email.
|
| Members are named as the dashboard names them, "<workspace>:<user>", so
| both sides meet in one person and the erase of a purged workspace takes
| these along. Sending the same list again changes nothing, so a round
| that fails is simply made up for by the next.
|
*/

package jobs

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/queue"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/models"
)

/*
Limits on telling the recorder about people: how many one call carries,
which is the most the recorder takes, and how long one call and one
round may take.
*/
const (
	recorderPeopleBatch   = 500
	recorderPeopleRequest = 15 * time.Second
	recorderPeopleRun     = 5 * time.Minute
)

/*
SyncRecorderPeopleArgs starts the hourly round.
*/
type SyncRecorderPeopleArgs struct{}

/*
Kind names the job.
*/
func (SyncRecorderPeopleArgs) Kind() string {
	return "sync_recorder_people"
}

/*
recorderPerson is one member of one workspace as the recorder takes
them. SignedUpAt is in milliseconds.
*/
type recorderPerson struct {
	ID         string            `json:"id"`
	SignedUpAt int64             `json:"signedUpAt"` //nolint:tagliatelle // The recorder's own field name.
	Traits     map[string]string `json:"traits"`
}

/*
SyncRecorderPeople sends the recorder every active member of every live
workspace. URL is the recorder's address for them and Token its API
token; with either empty the job sends nothing.
*/
type SyncRecorderPeople struct {
	DB    *database.DB
	HTTP  *httpclient.Client
	URL   string
	Token string
	Log   log.Logger
}

/*
Timeout bounds one round.
*/
func (*SyncRecorderPeople) Timeout() time.Duration { return recorderPeopleRun }

/*
Handle lists the members and sends them in batches. Any answer but a 2xx
fails the round.
*/
func (w *SyncRecorderPeople) Handle(ctx context.Context, _ *queue.Job[SyncRecorderPeopleArgs]) error {
	if w.URL == "" || w.Token == "" {
		return nil
	}

	people, err := w.people(ctx)
	if err != nil {
		return err
	}

	for batch := range slices.Chunk(people, recorderPeopleBatch) {
		if err := w.send(ctx, batch); err != nil {
			return err
		}
	}

	w.Log.InfoContext(ctx, "recorder people synced", log.Int("people", len(people)))

	return nil
}

/*
errRecorderRefused is a recorder's answer other than a 2xx.
*/
var errRecorderRefused = errors.New("recorder refused")

/*
send hands one batch to the recorder.
*/
func (w *SyncRecorderPeople) send(ctx context.Context, people []recorderPerson) error {
	res, err := w.HTTP.New().Timeout(recorderPeopleRequest).WithToken(w.Token).WithoutRedirects().
		Post(ctx, w.URL, map[string]any{"people": people})
	if err != nil {
		return fmt.Errorf("sync recorder people: %w", err)
	}

	if res.Status < 200 || res.Status > 299 {
		return fmt.Errorf("sync recorder people: %w: status %d", errRecorderRefused, res.Status)
	}

	return nil
}

/*
people lists the active members of every live workspace, each read inside
its own workspace.
*/
func (w *SyncRecorderPeople) people(ctx context.Context) ([]recorderPerson, error) {
	live, err := models.New(w.DB).ListWorkspaces(ctx)
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}

	var people []recorderPerson

	for _, ws := range live {
		workspace := models.PublicID(models.PrefixWorkspace, ws.ID)

		err := w.DB.Transaction(tenancy.With(ctx, ws.ID.String()), func(ctx context.Context, tx *database.Tx) error {
			signups, err := models.New(tx).ListWorkspaceSignups(ctx, ws.ID)
			if err != nil {
				return fmt.Errorf("list sign-ups: %w", err)
			}

			for _, s := range signups {
				user := models.PublicID(models.PrefixUser, s.UserID)
				people = append(people, recorderPerson{
					ID: workspace + ":" + user, SignedUpAt: s.SignedUpAt.UnixMilli(),
					Traits: map[string]string{
						"userId": user, "workspaceId": workspace, "workspaceName": ws.Name,
						"role": s.Role, "joinedVia": s.JoinedVia,
					},
				})
			}

			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("workspace %s: %w", ws.ID, err)
		}
	}

	return people, nil
}
