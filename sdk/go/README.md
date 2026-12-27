<p align="center">
  <a href="https://trydimmi.com/?utm_source=github&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">The dimmi SDK for Go</h3>

<p align="center">
  A typed client for the REST API, identity tokens for the messenger,<br>
  and webhook verification.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=github&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=github&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://github.com/dimmihq/dimmi-go/tags"><img alt="Latest version" src="https://img.shields.io/github/v/tag/dimmihq/dimmi-go?label=version&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://github.com/dimmihq/dimmi-go/tags"><img alt="Go 1.22+" src="https://img.shields.io/badge/Go-1.22%2B-00BC7D?style=for-the-badge&labelColor=002C22"></a>
  <a href="https://github.com/dimmihq/dimmi/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-00BC7D?style=for-the-badge&labelColor=002C22"></a>
</p>

<p align="center">
  <a href="https://trydimmi.com/?utm_source=github&utm_medium=readme&utm_content=nav">Website</a> ·
  <a href="https://trydimmi.com/docs/developers/sdks/go/?utm_source=github&utm_medium=readme&utm_content=nav">Docs</a> ·
  <a href="https://trydimmi.com/docs/api-reference/?utm_source=github&utm_medium=readme&utm_content=nav">API reference</a> ·
  <a href="https://github.com/dimmihq/dimmi/tree/main/sdk">All SDKs</a> ·
  <a href="https://github.com/dimmihq/dimmi/issues/new">Report a bug</a>
</p>

<p align="center">
  If dimmi looks useful to you, <a href="https://github.com/dimmihq/dimmi">give it a star</a>. It helps other teams find the project.
</p>

## Install

```sh
go get github.com/dimmihq/dimmi-go
```

## REST API

```go
import (
	dimmi "github.com/dimmihq/dimmi-go"
	"github.com/dimmihq/dimmi-go/api"
)

client, err := dimmi.New(
	dimmi.WithToken(os.Getenv("DIMMI_TOKEN")),    // default: $DIMMI_TOKEN
	dimmi.WithWorkspace("ws_..."),                // optional: a token works in its own workspace; default $DIMMI_WORKSPACE
	dimmi.WithBaseURL("https://support.acme.com"), // self-hosted; default dimmi cloud or $DIMMI_BASE_URL
)

// One typed method per operation, named after its operationId.
res, err := client.API.ConversationsIndexWithResponse(ctx, nil)
for _, c := range *res.JSON200.Data {
	subject := ""
	if c.Subject != nil {
		subject = *c.Subject
	}
	fmt.Println(c.Id, subject)
}

// Any path, decoded into your own type.
var contact struct{ Data api.Contact }
err = client.Do(ctx, "POST", "/contacts", nil, map[string]any{"email": "ada@example.com"}, &contact)
```

Every request through the client:

- carries `Authorization: Bearer <token>`, and the `Dimmi-Workspace` header when a workspace is set. A token works in its own workspace, so set one only to have dimmi refuse a token that belongs to another;
- retries 429, 503 and dropped connections up to 3 times (`WithMaxRetries`), honouring `Retry-After`;
- sends an `Idempotency-Key` with each POST, reused by its own retries. Only [some endpoints](https://trydimmi.com/docs/developers/api/idempotency/) read the key; a retried POST to any other may run twice. To set your own key, use `dimmi.WithIdempotencyKey(ctx, key)` or the request editor `dimmi.IdempotencyKey(key)`.

### Errors

Error answers come back as `*dimmi.Error`, from generated calls too:

```go
var apiErr *dimmi.Error
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.Status, apiErr.Code, apiErr.Message, apiErr.Fields["email"])
}
if errors.Is(err, dimmi.ErrNotFound) { ... }
```

The kinds you can match with `errors.Is`:

- `ErrBadRequest`
- `ErrUnauthorized`
- `ErrForbidden`
- `ErrNotFound`
- `ErrConflict`
- `ErrValidation`
- `ErrRateLimited`
- `ErrServer`

### Pagination

```go
// Cursor lists: follows meta.next_cursor.
it := dimmi.List[api.Conversation](client, "/conversations", url.Values{"limit": {"50"}})
for it.Next(ctx) {
	fmt.Println(it.Item().Id)
}
if err := it.Err(); err != nil { ... }

// Numbered pages: page=1, 2, ... until a short page.
all, err := dimmi.Pages[api.Audience](client, "/audiences", nil).All(ctx)
```

To add query parameters to a generated call, pass the `dimmi.Query(url.Values{...})` editor.

## Identity verification

Sign a short-lived token for the signed-in user. It uses the secret from Settings → Identity verification, or the private key whose public key you uploaded there.

```go
token, err := dimmi.SignIdentityToken(dimmi.User{
	ID: user.ID, Email: user.Email, EmailVerified: true, Name: user.Name,
	Company:    &dimmi.Company{ID: "acme", Name: "Acme"},
	Attributes: map[string]any{"plan": "pro"},
}, dimmi.IdentityOptions{}) // $DIMMI_IDENTITY_SECRET + $DIMMI_IDENTITY_KID, or $DIMMI_IDENTITY_PRIVATE_KEY
```

`Companies` lists up to 50 more companies the user belongs to; `Company` stays the default.

How a token is signed:

- With a shared secret, the token is HS256. The whole `dmi_idsec_...` string is the key.
- With a PKCS #8 PEM private key, it is ES256, RS256 or EdDSA, and `KeyID` is required.
- Tokens live 10 minutes by default and 1 hour at most.
- `Audience` and `Nonce` are optional.

To put the messenger on a page:

```go
html := dimmi.MessengerSnippet(dimmi.SnippetOptions{AppID: "wgt_...", Host: "https://trydimmi.com", Token: token})
```

Or let the messenger fetch fresh tokens from a route:

```go
http.Handle("/dimmi/token", dimmi.TokenHandler(func(r *http.Request) (*dimmi.User, error) {
	u := currentUser(r) // nil when nobody is signed in
	if u == nil { return nil, nil }
	return &dimmi.User{ID: u.ID, Email: u.Email}, nil
}, dimmi.IdentityOptions{}))
// and: dimmi.SnippetOptions{AppID: "wgt_...", Host: "...", IdentityURL: "/dimmi/token"}
```

## Webhooks

dimmi signs webhooks with [Standard Webhooks](https://www.standardwebhooks.com/). This SDK verifies them with the official library:

```go
wh, err := dimmi.NewWebhook(os.Getenv("DIMMI_WEBHOOK_SECRET")) // whsec_...
http.Handle("/dimmi/webhook", wh.Handler(func(r *http.Request, e *dimmi.Event) error {
	switch e.Type {
	case "conversation.created":
		var conv api.Conversation
		_ = e.DecodeObject(&conv)
	}
	return nil // an error answers 500, so dimmi retries
}))

// Or by hand, always over the raw body:
event, err := wh.Verify(body, r.Header) // errors.Is(err, dimmi.ErrWebhookVerification)
```

## Regenerating after API changes

`api/api.gen.go` is generated by [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen), and is never committed in this repository (.gitignore): run `make sdk-generate` (or the script below) after cloning and after the API changes. The release splits `sdk/go`, generated code included, into the read-only mirror [`dimmihq/dimmi-go`](https://github.com/dimmihq/dimmi-go), tagged `vX.Y.Z`, which is why the module path is `github.com/dimmihq/dimmi-go`: `go get` needs the generated code, and a module path must match the repository that serves it.

```sh
cd sdk/go
scripts/generate.sh                                   # reads ../../tests/contracts/api_v1.openapi.json
scripts/generate.sh path/to/openapi.json              # or a file
scripts/generate.sh http://localhost:8080/api/v1/openapi.json   # or a running server
go test ./...
```

What the script does:

1. `scripts/openapi30` turns dimmi's OpenAPI 3.1 document into the 3.0 form oapi-codegen reads. A `type: [X, "null"]` becomes `type: X` plus `nullable: true`, and `contentMediaType` is dropped.
2. oapi-codegen (pinned in the script) writes `api/api.gen.go` from `api/oapi-codegen.yaml`.
3. The script builds the module.

Never break the public API. If the spec drops or renames something the SDK exposes, keep the old name as a `// Deprecated:` alias in a hand-written file under `api/`, so existing code still compiles.

## Tests

```sh
cd sdk/go && go test ./...
```

## Contributing

This package is developed in [dimmihq/dimmi](https://github.com/dimmihq/dimmi/tree/main/sdk/go); `dimmihq/dimmi-go` is a read-only copy made at each release. Pull requests are welcome there; start with [CONTRIBUTING.md](https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md).

<br>

<p align="center">
  <a href="https://trydimmi.com/?utm_source=github&utm_medium=readme&utm_content=banner">
    <img alt="dimmi: the open customer support platform. Open source and MIT licensed, on dimmi Cloud or your own server." src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/banner.webp" width="100%">
  </a>
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=github&utm_medium=readme&utm_content=footer"><b>Start free</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=github&utm_medium=readme&utm_content=footer"><b>Self-host it</b></a> ·
  <a href="https://trydimmi.com/docs/?utm_source=github&utm_medium=readme&utm_content=footer">Docs</a> ·
  <a href="https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md">Contributing</a> ·
  <a href="https://github.com/dimmihq/dimmi/blob/main/SECURITY.md">Security</a>
</p>
