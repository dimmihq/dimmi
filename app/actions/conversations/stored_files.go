/*
|--------------------------------------------------------------------------
| Stored Files
|--------------------------------------------------------------------------
|
| Files reach the disk before the transaction that writes their message,
| so a slow download never holds a transaction open. Once the message
| is written, each file is recorded on it and waits for its malware scan.
| A message written outside an inbound delivery, such as a note a
| teammate wrote in a chat app, keeps its files the same way.
|
*/

package conversations

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/jobs"
	"github.com/dimmihq/dimmi/app/models"
)

/*
attachStored records the stored files on the message, in the writer's
transaction, each pending its scan.
*/
func (r *ReceiveInboundMessage) attachStored(ctx context.Context, w *Writer, message models.Message,
	files []storedFile,
) error {
	for _, f := range files {
		row, err := w.Q.CreateEmailAttachment(ctx, models.CreateEmailAttachmentParams{
			WorkspaceID: message.WorkspaceID, MessageID: &message.ID, UploadedByID: message.AuthorID,
			Disk: r.DiskName, Path: f.path, Filename: f.file.Filename, ContentType: f.file.ContentType,
			SizeBytes: f.size, Sha256: &f.sum, Inline: f.file.Inline, ContentID: optional(f.file.ContentID),
			ScanStatus: "pending", Now: r.Clock.Now(),
		})
		if err != nil {
			return fmt.Errorf("record attachment: %w", err)
		}

		err = r.Queue.PushTx(ctx, w.Tx, jobs.ScanAttachmentArgs{WorkspaceID: message.WorkspaceID, AttachmentID: row.ID})
		if err != nil {
			return fmt.Errorf("queue attachment scan: %w", err)
		}
	}

	return nil
}

/*
StoredFiles are attachments written to disk ahead of the message they
belong to.
*/
type StoredFiles struct {
	files []storedFile
}

/*
StoreFiles writes the attachments to disk, before the transaction that
writes their message.
*/
func (r *ReceiveInboundMessage) StoreFiles(ctx context.Context, workspaceID ids.UUID,
	files []contracts.InboundAttachment,
) (StoredFiles, error) {
	stored, err := r.writeFiles(ctx, workspaceID, files)

	return StoredFiles{files: stored}, err
}

/*
AttachFiles records the stored files on the message the writer wrote,
in its transaction.
*/
func (r *ReceiveInboundMessage) AttachFiles(ctx context.Context, w *Writer, message models.Message,
	files StoredFiles,
) error {
	return r.attachStored(ctx, w, message, files.files)
}
