/*
|--------------------------------------------------------------------------
| Inbox Routes
|--------------------------------------------------------------------------
|
| The shared inbox's part of the API: inboxes, contacts, conversations
| and their timelines, counts, read state and search. Every route works
| inside the workspace the request names, behind the same guards as the
| rest of the workspace routes. Reading takes conversations:read or
| contacts:read, writing their write abilities; managing inboxes is a
| settings change.
|
*/

package routes

import (
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/middleware"
	"github.com/dimmihq/dimmi/framework/http/pagination"
	"github.com/dimmihq/dimmi/framework/routing"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/contacts"
	v1 "github.com/dimmihq/dimmi/app/http/controllers/api/v1"
)

/*
uploadOverhead is room past a file's limit for the request around it.
*/
const uploadOverhead = 16 << 10

/*
inboxControllers are the inbox's controllers, built once with the
actions they call.
*/
type inboxControllers struct {
	inboxes       *v1.InboxController
	contacts      *v1.ContactController
	conversations *v1.ConversationController
	messages      *v1.ConversationMessageController
	views         *v1.InboxViewController
}

/*
newInboxControllers builds the inbox's controllers.
*/
func newInboxControllers(a *app.App) inboxControllers {
	acts, cursors := a.Actions.Inbox, pagination.NewCursors(a.DerivedKey(v1.CursorKeyPurpose))

	return inboxControllers{
		inboxes: &v1.InboxController{
			List: acts.ListInboxes, Show: acts.ShowInbox, Create: acts.CreateInbox, Change: acts.UpdateInbox,
			Remove: acts.DeleteInbox, Access: acts.SetInboxAccess,
			Status: a.Actions.AssignmentStatus, IDs: a.IDs,
		},
		contacts: &v1.ContactController{
			List: acts.ListContacts, Show: acts.ShowContact, Create: acts.CreateContact, Upsert: acts.UpsertContact,
			Change: acts.UpdateContact, Companies: acts.ChangeCompany, Conversations: acts.ListRecordConversations,
			IDs: a.IDs, Cursors: cursors, Clock: a.Clock,
		},
		conversations: &v1.ConversationController{
			List: acts.ListConversations, Show: acts.ShowConversation, Create: acts.CreateConversation,
			Apply: acts.ApplyChanges, Neighbors: acts.ShowNeighbors, Trash: acts.TrashConversation,
			Restore: acts.RestoreConversation, Viewers: a.Viewers, SLA: a.Actions.SLA, IDs: a.IDs, Cursors: cursors,
		},
		messages: &v1.ConversationMessageController{
			List: acts.ListMessages, Reply: acts.Reply, Note: acts.AddNote, Relay: acts.AddContactMessage,
			Import: acts.ImportMessage,
			Delete: acts.DeleteMessage, Edit: acts.EditNote, Original: acts.ShowOriginal, Raw: acts.DownloadOriginal,
			Resend: acts.RetryDelivery, IDs: a.IDs, Cursors: cursors,
		},
		views: &v1.InboxViewController{
			Counts: acts.CountConversations, ReadShow: acts.ShowReadState, ReadSave: acts.UpdateReadState,
			Search: acts.Search, IDs: a.IDs, Clock: a.Clock,
		},
	}
}

/*
inboxRoutes declares the inbox's routes.
*/
func inboxRoutes(r *routing.Router, a *app.App) {
	r.Middleware("csrf", "session", "auth", "workspace", "api.throttle")

	c := newInboxControllers(a)

	routing.Get(r, "/inboxes", "inboxes.index", c.inboxes.Index).Ability("conversations:read")
	routing.Post(r, "/inboxes", "inboxes.store", c.inboxes.Store).Ability("settings:write")
	routing.Get(r, "/inboxes/{inbox}", "inboxes.show", c.inboxes.Get).Ability("conversations:read")
	routing.Patch(r, "/inboxes/{inbox}", "inboxes.update", c.inboxes.Update).Ability("settings:write")
	routing.Delete(r, "/inboxes/{inbox}", "inboxes.destroy", c.inboxes.Destroy).Ability("settings:write")
	routing.Put(r, "/inboxes/{inbox}/access", "inboxes.access.update", c.inboxes.UpdateAccess).
		Ability("settings:write")
	routing.Get(r, "/inboxes/{inbox}/assignment-status", "inboxes.assignment-status.show",
		c.inboxes.AssignmentStatus).Ability("settings:read")

	routing.Get(r, "/contacts", "contacts.index", c.contacts.Index).Ability("contacts:read").
		Lists(v1.ContactListing()).Query(numberedPagesQuery()...).Query(routing.QueryParam{
		Name: "conditions", Description: "Audience conditions as JSON, the same a saved audience holds.",
	})
	routing.Post(r, "/contacts", "contacts.store", c.contacts.Store).Ability("contacts:write").
		Middleware("idempotent")
	files := &v1.AttachmentController{Upload: a.Actions.Inbox.UploadFile, Disks: a.Storage, Errors: a.Errors}
	r.Handle(fhttp.MethodPost, "/attachments", "attachments.store", fhttp.HandlerFunc(files.Store)).
		Ability("conversations:write").Use(middleware.BodyLimit(v1.MaxMemberUploadBytes + uploadOverhead)).
		Query(routing.QueryParam{Name: "filename", Description: "Name of the uploaded file. Required."})
	routing.Get(r, "/contacts/{contact}", "contacts.show", c.contacts.Get).Ability("contacts:read")
	routing.Patch(r, "/contacts/{contact}", "contacts.update", c.contacts.Update).Ability("contacts:write")
	routing.Post(r, "/contacts/{contact}/companies", "contacts.companies.store", c.contacts.StoreCompany).
		Ability("contacts:write").Status(fhttp.StatusOK)
	routing.Delete(r, "/contacts/{contact}/companies/{company}", "contacts.companies.destroy",
		c.contacts.DestroyCompany).Ability("contacts:write").Status(fhttp.StatusOK)
	routing.Post(r, "/contacts/{contact}/companies/{company}/default", "contacts.companies.default.store",
		c.contacts.StoreDefaultCompany).Ability("contacts:write").Status(fhttp.StatusOK)
	contactNoteRoutes(r, a)

	conversationRoutes(r, c)
	mergeRoutes(r, a, c)

	routing.Get(r, "/conversation-counts", "conversation-counts.index", c.views.CountIndex).Internal().
		Ability("conversations:read")
	routing.Get(r, "/search", "search.index", c.views.SearchIndex).Internal().Ability("conversations:read").Query(
		routing.QueryParam{Name: "q", Description: "Search text."},
		routing.QueryParam{Name: "limit", Description: "How many results of each kind to answer."},
	)

	inboxViewRoutes(r, a)
}

/*
conversationRoutes declares the routes on conversations and their
timelines.
*/
func conversationRoutes(r *routing.Router, c inboxControllers) {
	conv := "/conversations/{conversation}"

	routing.Get(r, "/conversations", "conversations.index", c.conversations.Index).Ability("conversations:read").
		Lists(v1.ConversationListing())
	routing.Post(r, "/conversations", "conversations.store", c.conversations.Store).Ability("conversations:write").
		Middleware("idempotent")
	routing.Get(r, conv, "conversations.show", c.conversations.Get).Ability("conversations:read")
	routing.Patch(r, conv, "conversations.update", c.conversations.Update).Ability("conversations:write")
	routing.Delete(r, conv, "conversations.destroy", c.conversations.Destroy).Ability("conversations:write").
		Status(fhttp.StatusNoContent)
	routing.Post(r, conv+"/restore", "conversations.restore.store", c.conversations.StoreRestore).
		Ability("conversations:write").Status(fhttp.StatusOK)
	routing.Get(r, conv+"/neighbors", "conversations.neighbors.index", c.conversations.ListNeighbors).Internal().
		Ability("conversations:read").Lists(v1.ConversationListing())
	routing.Get(r, conv+"/read-state", "conversations.read-state.show", c.views.ReadState).Internal().
		Ability("conversations:read")
	routing.Patch(r, conv+"/read-state", "conversations.read-state.update", c.views.UpdateReadState).Internal().
		Ability("conversations:read")
	routing.Get(r, conv+"/messages", "conversations.messages.index", c.messages.Index).
		Ability("conversations:read").Lists(v1.TimelineListing()).Query(
		routing.QueryParam{Name: "before", Description: "The prev_cursor of a page, to read older entries."},
		routing.QueryParam{Name: "after", Description: "The next_cursor of a page, to read newer entries."},
	)
	routing.Get(r, conv+"/messages/{message}/original", "conversations.messages.original.show",
		c.messages.ShowOriginal).Ability("conversations:read")
	routing.Get(r, conv+"/messages/{message}/original/raw", "conversations.messages.original.raw",
		c.messages.DownloadRaw).Ability("conversations:read")
	routing.Post(r, conv+"/messages", "conversations.messages.store", c.messages.Store).
		Ability("conversations:write").Middleware("idempotent")
	routing.Post(r, conv+"/replies", "conversations.replies.store", c.messages.StoreReply).
		Ability("conversations:write").Middleware("idempotent")
	routing.Post(r, conv+"/messages/{message}/retry", "conversations.messages.retry", c.messages.Retry).
		Ability("conversations:write")
	routing.Post(r, conv+"/notes", "conversations.notes.store", c.messages.StoreNote).
		Ability("conversations:write").Middleware("idempotent")
	routing.Delete(r, conv+"/messages/{message}", "conversations.messages.destroy", c.messages.Destroy).
		Ability("conversations:write").Status(fhttp.StatusOK)
	routing.Patch(r, conv+"/messages/{message}", "conversations.messages.update", c.messages.Patch).
		Ability("conversations:write")
}

/*
contactNoteRoutes declares the notes the team keeps about a customer or
a company. A note of either is changed and removed at /contact-notes.
*/
func contactNoteRoutes(r *routing.Router, a *app.App) {
	notes := &v1.ContactNoteController{IDs: a.IDs, Notes: &contacts.Notes{DB: a.DB, Clock: a.Clock}}

	routing.Get(r, "/contacts/{contact}/notes", "contacts.notes.index", notes.Index).Ability("contacts:read")
	routing.Post(r, "/contacts/{contact}/notes", "contacts.notes.store", notes.Store).Ability("contacts:write").
		Status(fhttp.StatusCreated)
	routing.Get(r, "/companies/{company}/notes", "companies.notes.index", notes.CompanyIndex).
		Ability("contacts:read")
	routing.Post(r, "/companies/{company}/notes", "companies.notes.store", notes.CompanyStore).
		Ability("contacts:write").Status(fhttp.StatusCreated)
	routing.Patch(r, "/contact-notes/{note}", "contact-notes.update", notes.Update).Ability("contacts:write")
	routing.Delete(r, "/contact-notes/{note}", "contact-notes.destroy", notes.Destroy).Ability("contacts:write").
		Status(fhttp.StatusNoContent)
}
