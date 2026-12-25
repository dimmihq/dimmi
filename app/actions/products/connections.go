/*
|--------------------------------------------------------------------------
| Product Connections
|--------------------------------------------------------------------------
|
| Where Operator finds a customer's product and the test account it signs
| in with. Teammates who read articles may see the connections; only
| those who manage the agent's connections change them. A password and an
| authenticator key are only ever written: they are sealed with the
| workspace's keys, bound to their row, and typed into the product's own
| page by the server, never shown to a teammate, a model or a log.
|
*/

package products

import (
	"context"
	"encoding/base32"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/encryption"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/ai/actionkit"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The bounds of a connection.
*/
const (
	maxName         = 60
	maxInstructions = 2000
	maxHosts        = 20
	maxConnections  = 20
)

/*
Connections manages a workspace's product connections.
*/
type Connections struct {
	DB    *database.DB
	Clock clock.Clock
	Keys  *encryption.Keys
	HTTP  *httpclient.Client
}

/*
ConnectionInput is a connection to create, or the fields of one to
change: nil leaves a field as it is. Password and AuthenticatorKey are
written only; an empty one clears it.
*/
type ConnectionInput struct {
	Membership       authz.Membership
	Name             *string
	Address          *string
	SignInAddress    *string
	Username         *string
	Password         *string
	AuthenticatorKey *string
	Instructions     *string
	Hosts            *[]string
}

/*
Secrets is a connection's opened secret. It never prints its values.
*/
type Secrets struct {
	Password         string `json:"password,omitempty"`
	AuthenticatorKey string `json:"authenticator_key,omitempty"`
}

/*
String hides the secret.
*/
func (Secrets) String() string { return "[redacted]" }

/*
GoString hides the secret.
*/
func (Secrets) GoString() string { return "[redacted]" }

/*
Format hides the secret whatever the verb.
*/
func (Secrets) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte("[redacted]")) }

/*
slot binds a sealed column to its row.
*/
func slot(c models.ProductConnection, column string) encryption.Slot {
	return encryption.Slot{
		Scope: encryption.Scope{Kind: "workspace", ID: c.WorkspaceID.String()},
		AAD:   []byte("product_connections." + column + ":" + c.ID.String()),
	}
}

/*
RequireRead checks the caller may see the product connections.
*/
func RequireRead(m authz.Membership) error {
	if !m.Can("articles:read") {
		return exceptions.ErrForbidden
	}

	return nil
}

/*
RequireManage checks the caller may change the product connections.
*/
func RequireManage(m authz.Membership) error {
	if !m.Can("ai_actions:manage") {
		return exceptions.ErrForbidden
	}

	return nil
}

/*
List returns the workspace's connections.
*/
func (c *Connections) List(ctx context.Context, m authz.Membership) ([]models.ProductConnection, error) {
	if err := RequireRead(m); err != nil {
		return nil, err
	}

	var out []models.ProductConnection

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = models.New(tx).ListProductConnections(ctx, m.Workspace.ID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list product connections: %w", err)
	}

	return out, nil
}

/*
Show returns one connection.
*/
func (c *Connections) Show(ctx context.Context, m authz.Membership, id ids.UUID) (models.ProductConnection, error) {
	if err := RequireRead(m); err != nil {
		return models.ProductConnection{}, err
	}

	var out models.ProductConnection

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error

		out, err = find(ctx, tx, m.Workspace.ID, id)

		return err
	})

	return out, err
}

/*
Create stores a new connection and seals its secret.
*/
func (c *Connections) Create(ctx context.Context, in ConnectionInput) (models.ProductConnection, error) {
	if err := RequireManage(in.Membership); err != nil {
		return models.ProductConnection{}, err
	}

	fields, err := c.fields(models.ProductConnection{WorkspaceID: in.Membership.Workspace.ID, Hosts: []string{}}, in)
	if err != nil {
		return models.ProductConnection{}, err
	}

	var out models.ProductConnection

	err = c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)

		existing, err := q.ListProductConnections(ctx, fields.WorkspaceID)
		if err != nil {
			return fmt.Errorf("list product connections: %w", err)
		}

		if len(existing) >= maxConnections {
			return fault.New(fault.Invalid, "too_many_connections",
				fmt.Sprintf("A workspace can connect up to %d products.", maxConnections))
		}

		row, err := q.CreateProductConnection(ctx, models.CreateProductConnectionParams{
			WorkspaceID: fields.WorkspaceID, Name: fields.Name, Address: fields.Address,
			SignInAddress: fields.SignInAddress, Username: fields.Username, Instructions: fields.Instructions,
			Hosts: fields.Hosts, CreatedByMemberID: &in.Membership.Member.ID, Now: c.Clock.Now(),
		})
		if err != nil {
			return writeError(err)
		}

		out, err = c.seal(ctx, q, row, in)

		return err
	})

	return out, err
}

/*
Update changes a connection's fields and, when one is sent, its secret.
*/
func (c *Connections) Update(ctx context.Context, id ids.UUID, in ConnectionInput) (models.ProductConnection, error) {
	if err := RequireManage(in.Membership); err != nil {
		return models.ProductConnection{}, err
	}

	var out models.ProductConnection

	err := c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)

		current, err := find(ctx, tx, in.Membership.Workspace.ID, id)
		if err != nil {
			return err
		}

		fields, err := c.fields(current, in)
		if err != nil {
			return err
		}

		if err := moved(current, fields, in); err != nil {
			return err
		}

		row, err := q.UpdateProductConnection(ctx, models.UpdateProductConnectionParams{
			WorkspaceID: current.WorkspaceID, ID: current.ID, Name: fields.Name, Address: fields.Address,
			SignInAddress: fields.SignInAddress, Username: fields.Username, Instructions: fields.Instructions,
			Hosts: fields.Hosts, Now: c.Clock.Now(),
		})
		if err != nil {
			return writeError(err)
		}

		out, err = c.seal(ctx, q, row, in)

		return err
	})

	return out, err
}

/*
moved refuses to send a stored password somewhere new: a connection
whose host changes needs its secret written again, so nobody can read
one by pointing the connection at a page of their own.
*/
func moved(before, after models.ProductConnection, in ConnectionInput) error {
	if len(before.CredentialsEncrypted) == 0 || in.Password != nil {
		return nil
	}

	was := Hosts(before)
	for _, host := range Hosts(after) {
		if !slices.Contains(was, host) {
			return fault.New(fault.Invalid, "password_required",
				"Enter the password again when you change where the product is.").OnField("password")
		}
	}

	return nil
}

/*
fields applies the input to a connection and checks the result.
*/
func (c *Connections) fields(row models.ProductConnection, in ConnectionInput) (models.ProductConnection, error) {
	if in.Name != nil {
		row.Name = strings.TrimSpace(*in.Name)
	}

	if row.Name == "" || len([]rune(row.Name)) > maxName {
		return row, invalid("name", fmt.Sprintf("Give it a name of up to %d characters.", maxName))
	}

	if err := c.places(&row, in); err != nil {
		return row, err
	}

	if in.Username != nil {
		row.Username = nil
		if name := strings.TrimSpace(*in.Username); name != "" {
			row.Username = &name
		}
	}

	if in.Instructions != nil {
		row.Instructions = strings.TrimSpace(*in.Instructions)
	}

	if len([]rune(row.Instructions)) > maxInstructions {
		return row, invalid("instructions", fmt.Sprintf("Keep the steps under %d characters.", maxInstructions))
	}

	return row, checkSecret(in)
}

/*
places applies where the product is: its address, its sign-in page and
the other hosts it needs.
*/
func (c *Connections) places(row *models.ProductConnection, in ConnectionInput) error {
	var err error

	if in.Address != nil {
		if row.Address, err = c.address("address", *in.Address); err != nil {
			return err
		}
	}

	if row.Address == "" {
		return invalid("address", "Enter the address of your product.")
	}

	if in.SignInAddress != nil {
		row.SignInAddress = nil

		if strings.TrimSpace(*in.SignInAddress) != "" {
			address, err := c.address("sign_in_address", *in.SignInAddress)
			if err != nil {
				return err
			}

			row.SignInAddress = &address
		}
	}

	if in.Hosts != nil {
		row.Hosts, err = c.hosts(*in.Hosts)
	}

	return err
}

/*
checkSecret refuses an authenticator key no code can be made from.
*/
func checkSecret(in ConnectionInput) error {
	if in.AuthenticatorKey == nil || plainKey(*in.AuthenticatorKey) == "" {
		return nil
	}

	key := plainKey(*in.AuthenticatorKey)
	if _, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(key); err != nil {
		return invalid("authenticator_key", "This is not an authenticator setup key. Copy the letters and numbers "+
			"your product shows beside the QR code.")
	}

	return nil
}

/*
plainKey is an authenticator key without the spaces and case it is often
shown in.
*/
func plainKey(key string) string {
	return strings.TrimRight(strings.ToUpper(strings.Join(strings.Fields(key), "")), "=")
}

/*
address checks an address a session may open. Unlike an API's, it may
carry a query and a fragment, since some products keep their sign-in
page behind one.
*/
func (c *Connections) address(field, value string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(value))
	if err != nil || u.Host == "" || u.User != nil {
		return "", invalid(field, "Enter a full address, such as https://app.example.com.")
	}

	base := *u
	base.RawQuery, base.Fragment = "", ""

	if _, err := actionkit.NormalizeBaseURL(base.String(), c.HTTP); err != nil {
		if errors.Is(err, exceptions.ErrActionHostBlocked) {
			return "", invalid(field, "dimmi can't open this address. It must be a public https address.")
		}

		return "", invalid(field, "Enter a full address, such as https://app.example.com.")
	}

	u.Host = strings.ToLower(u.Host)

	return u.String(), nil
}

/*
hosts checks the extra hosts a session may reach.
*/
func (c *Connections) hosts(list []string) ([]string, error) {
	out := []string{}

	for _, host := range list {
		host = strings.ToLower(strings.TrimSpace(host))
		if host == "" || slices.Contains(out, host) {
			continue
		}

		bare := strings.TrimPrefix(host, "*.")
		if strings.ContainsAny(bare, "/:*@? ") || !strings.Contains(bare, ".") ||
			c.HTTP.CheckAddress(bare+":443") != nil {
			return nil, invalid("hosts", fmt.Sprintf(
				"%q is not a host such as files.example.com or *.example.com.", host))
		}

		out = append(out, host)
	}

	if len(out) > maxHosts {
		return nil, invalid("hosts", fmt.Sprintf("List up to %d other hosts.", maxHosts))
	}

	return out, nil
}

/*
Hosts are every host a session on the connection may reach.
*/
func Hosts(row models.ProductConnection) []string {
	out := []string{}
	add := func(address string) {
		if u, err := url.Parse(address); err == nil && u.Hostname() != "" && !slices.Contains(out, u.Hostname()) {
			out = append(out, strings.ToLower(u.Hostname()))
		}
	}

	add(row.Address)

	if row.SignInAddress != nil {
		add(*row.SignInAddress)
	}

	for _, host := range row.Hosts {
		if !slices.Contains(out, host) {
			out = append(out, host)
		}
	}

	return out
}

/*
seal stores the secret the input sent, if any. A part that was not sent
stays as it was.
*/
func (c *Connections) seal(ctx context.Context, q *models.Queries, row models.ProductConnection, in ConnectionInput,
) (models.ProductConnection, error) {
	if in.Password == nil && in.AuthenticatorKey == nil {
		return row, nil
	}

	secrets, err := OpenSecrets(ctx, c.Keys, row)
	if err != nil {
		return row, err
	}

	if in.Password != nil {
		secrets.Password = *in.Password
	}

	if in.AuthenticatorKey != nil {
		secrets.AuthenticatorKey = plainKey(*in.AuthenticatorKey)
	}

	var sealed encryption.Sealed
	if secrets != (Secrets{}) {
		if sealed, err = encryption.Seal(ctx, c.Keys, slot(row, "credentials_encrypted"), secrets); err != nil {
			return row, fmt.Errorf("seal product credentials: %w", err)
		}
	}

	out, err := q.SetProductConnectionCredentials(ctx, models.SetProductConnectionCredentialsParams{
		WorkspaceID: row.WorkspaceID, ID: row.ID, CredentialsEncrypted: sealed, Now: c.Clock.Now(),
	})
	if err != nil {
		return row, fmt.Errorf("store product credentials: %w", err)
	}

	return out, nil
}

/*
OpenSecrets opens a connection's secret, empty when it has none.
*/
func OpenSecrets(ctx context.Context, keys *encryption.Keys, row models.ProductConnection) (Secrets, error) {
	if len(row.CredentialsEncrypted) == 0 {
		return Secrets{}, nil
	}

	out, err := encryption.Open[Secrets](ctx, keys, row.CredentialsEncrypted, slot(row, "credentials_encrypted").AAD)
	if err != nil {
		return Secrets{}, fmt.Errorf("open product credentials: %w", err)
	}

	return out, nil
}

/*
SealSession and OpenSession keep what a visit was signed in with.
*/
func SealSession(ctx context.Context, keys *encryption.Keys, row models.ProductConnection, in browser.Storage,
) (encryption.Sealed, error) {
	sealed, err := encryption.Seal(ctx, keys, slot(row, "session_encrypted"), in)
	if err != nil {
		return nil, fmt.Errorf("seal product session: %w", err)
	}

	return sealed, nil
}

/*
OpenSession opens what the last visit was signed in with, empty when it
kept nothing.
*/
func OpenSession(ctx context.Context, keys *encryption.Keys, row models.ProductConnection) (browser.Storage, error) {
	if len(row.SessionEncrypted) == 0 {
		return browser.Storage{}, nil
	}

	out, err := encryption.Open[browser.Storage](ctx, keys, row.SessionEncrypted, slot(row, "session_encrypted").AAD)
	if err != nil {
		return browser.Storage{}, fmt.Errorf("open product session: %w", err)
	}

	return out, nil
}

/*
Delete removes a connection and shreds its secrets. Screenshots already
in articles stay; they can no longer be taken again.
*/
func (c *Connections) Delete(ctx context.Context, m authz.Membership, id ids.UUID) error {
	if err := RequireManage(m); err != nil {
		return err
	}

	return c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		n, err := models.New(tx).DeleteProductConnection(ctx, models.DeleteProductConnectionParams{
			WorkspaceID: m.Workspace.ID, ID: id, Now: c.Clock.Now(),
		})
		if err != nil {
			return fmt.Errorf("delete product connection: %w", err)
		}

		if n == 0 {
			return exceptions.ErrNotFound
		}

		return nil
	})
}

/*
find returns a live connection of the workspace, or not found.
*/
func find(ctx context.Context, tx *database.Tx, workspaceID, id ids.UUID) (models.ProductConnection, error) {
	row, err := models.New(tx).FindProductConnection(ctx, models.FindProductConnectionParams{
		WorkspaceID: workspaceID, ID: id,
	})
	if errors.Is(err, database.ErrNotFound) {
		return row, exceptions.ErrNotFound
	}

	if err != nil {
		return row, fmt.Errorf("find product connection: %w", err)
	}

	return row, nil
}

/*
writeError maps a duplicate name to a field error.
*/
func writeError(err error) error {
	if database.IsUniqueViolation(err, "") {
		return invalid("name", "Another connection already uses this name.")
	}

	return fmt.Errorf("save product connection: %w", err)
}

/*
invalid refuses one field.
*/
func invalid(field, message string) error {
	return fault.New(fault.Invalid, field+"_invalid", message).OnField(field)
}

/*
SignedIn keeps what a visit signed in with, so the next one starts
there.
*/
func (c *Connections) SignedIn(ctx context.Context, row models.ProductConnection, in browser.Storage) error {
	sealed, err := SealSession(ctx, c.Keys, row, in)
	if err != nil {
		return err
	}

	now := c.Clock.Now()

	return c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		return models.New(tx).RecordProductSignIn(ctx, models.RecordProductSignInParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, SessionEncrypted: sealed, Now: now,
		})
	})
}

/*
SignInFailed notes why a visit could not sign in, for the settings page.
*/
func (c *Connections) SignInFailed(ctx context.Context, row models.ProductConnection, why string) error {
	return c.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		return models.New(tx).RecordProductSignInFailure(ctx, models.RecordProductSignInFailureParams{
			WorkspaceID: row.WorkspaceID, ID: row.ID, LastError: &why, Now: c.Clock.Now(),
		})
	})
}
