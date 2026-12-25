package videos

import (
	"context"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/integrations/presenter"
)

/*
InstalledKeys are the install's own keys for presenters, the same for
every workspace.
*/
type InstalledKeys struct {
	Picture presenter.Access
	Clip    presenter.Access
}

/*
Pictures is how presenters are drawn and dressed.
*/
func (k *InstalledKeys) Pictures(context.Context, ids.UUID) (presenter.Access, error) {
	return k.Picture, nil
}

/*
Clips is how they are put on camera.
*/
func (k *InstalledKeys) Clips(context.Context, ids.UUID) (presenter.Access, error) {
	return k.Clip, nil
}
