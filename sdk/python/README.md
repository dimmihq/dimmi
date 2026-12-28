<p align="center">
  <a href="https://trydimmi.com/?utm_source=pypi&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">The dimmi SDK for Python</h3>

<p align="center">
  The REST API, identity tokens for the messenger<br>
  and webhook verification.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=pypi&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=pypi&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://pypi.org/project/dimmi-sdk/"><img alt="Latest version" src="https://img.shields.io/pypi/v/dimmi-sdk?label=pypi&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://pypi.org/project/dimmi-sdk/"><img alt="Python 3.10+" src="https://img.shields.io/badge/Python-3.10%2B-00BC7D?style=for-the-badge&labelColor=002C22"></a>
  <a href="https://github.com/dimmihq/dimmi/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-00BC7D?style=for-the-badge&labelColor=002C22"></a>
</p>

<p align="center">
  <a href="https://trydimmi.com/?utm_source=pypi&utm_medium=readme&utm_content=nav">Website</a> ·
  <a href="https://trydimmi.com/docs/developers/sdks/python/?utm_source=pypi&utm_medium=readme&utm_content=nav">Docs</a> ·
  <a href="https://trydimmi.com/docs/api-reference/?utm_source=pypi&utm_medium=readme&utm_content=nav">API reference</a> ·
  <a href="https://github.com/dimmihq/dimmi/tree/main/sdk">All SDKs</a> ·
  <a href="https://github.com/dimmihq/dimmi/issues/new">Report a bug</a>
</p>

<p align="center">
  If dimmi looks useful to you, <a href="https://github.com/dimmihq/dimmi">give it a star</a>. It helps other teams find the project.
</p>

## Install

```sh
pip install dimmi-sdk
```

## REST API

```python
from dimmi import Dimmi

client = Dimmi(
    token="dmi_...",            # or DIMMI_API_TOKEN / DIMMI_TOKEN
    workspace="ws_...",         # optional: a token works in its own workspace; or DIMMI_WORKSPACE
    base_url="https://trydimmi.com",  # or DIMMI_BASE_URL; your origin when self-hosting
    max_retries=3,
    timeout=30,
)

contact = client.post("/contacts", json={"email": "ada@example.com", "name": "Ada"})["data"]
conversation = client.post(
    "/conversations",
    json={"contact": {"id": contact["id"]}, "inbox_id": "inbox_...", "author": "contact",
          "body": "Hi, I need help with billing."},
    idempotency_key="order-1234-help",
)["data"]

for item in client.paginate("/conversations", {"filter[status]": "open"}):   # cursor lists
    print(item["id"])

for article in client.pages("/some-page-numbered-list"):            # page-number lists
    ...

client.request("PATCH", f"/contacts/{contact['id']}", json={"name": "Ada L."})
```

- Every request carries `Authorization: Bearer`, and `Dimmi-Workspace` when
  a workspace is set. A token works in its own workspace; naming another
  is refused.
- 429 and 503 answers are retried `max_retries` times. The wait follows
  `Retry-After`, capped at 60 seconds; otherwise exponential backoff.
- Connection failures are retried too.
- Every POST gets an `Idempotency-Key` (a uuid4 unless you pass
  `idempotency_key=`). Only [some endpoints](https://trydimmi.com/docs/developers/api/idempotency/)
  read the key: a retried POST to one of them never acts twice, and to
  any other it may.
- Responses of 400 and above raise typed errors.

### Every operation, generated

`client.api` is a client generated from the OpenAPI spec with
[openapi-python-client](https://github.com/openapi-generators/openapi-python-client).
It shares the same httpx client, so auth, retries and errors apply.

```python
from dimmi._generated.api.default import conversations_index, contacts_store
from dimmi._generated.models import ContactBody

page = conversations_index.sync(client=client.api)
```

Operations live in `dimmi._generated.api.default`, one module per
`operationId` (`contacts.store` becomes `contacts_store`). Each has
`sync`, `sync_detailed`, `asyncio` and `asyncio_detailed`.

### Async

```python
from dimmi import AsyncDimmi

async with AsyncDimmi() as client:
    async for conversation in client.paginate("/conversations"):
        ...
```

### Errors

```python
from dimmi import DimmiError, ValidationError, RateLimitError

try:
    client.post("/contacts", json={"email": "not-an-email"})
except ValidationError as error:
    print(error.status, error.code, error.message, error.fields)  # fields: {"email": ["..."]}
except DimmiError as error:
    ...
```

| Status | Error                                            |
| ------ | ------------------------------------------------ |
| 400    | `BadRequestError`                                |
| 401    | `AuthenticationError`                            |
| 403    | `PermissionDeniedError`                          |
| 404    | `NotFoundError`                                  |
| 409    | `ConflictError`                                  |
| 422    | `ValidationError`                                |
| 429    | `RateLimitError` (after retries; `.retry_after`) |
| 5xx    | `ServerError`                                    |

All subclass `DimmiError(status, code, message, fields)`.

## Identify users to the messenger

Sign a short-lived token for the signed-in user on your server. Never
send the secret to a browser.

```python
from dimmi import sign_identity_token, messenger_snippet

token = sign_identity_token(
    {
        "id": user.id,                      # required
        "email": user.email,
        "email_verified": user.email_confirmed,
        "name": user.name,
        "signed_up_at": user.created_at,    # datetime, date, epoch or ISO string
        "attributes": {"plan": "pro"},      # snake_case keys, flat values
        "company": {"id": org.id, "name": org.name},
    },
    # secret= or DIMMI_IDENTITY_SECRET (dmi_idsec_..., HS256)
    # private_key= or DIMMI_IDENTITY_PRIVATE_KEY (PKCS #8 PEM: ES256, RS256, EdDSA)
    # kid= or DIMMI_IDENTITY_KID (required with a private key)
    expires_in=600,
)

html = messenger_snippet("wgt_...", "https://trydimmi.com", token=token)
```

Fields: `id`, `email`, `email_verified`, `name`, `phone`,
`phone_verified`, `avatar_url`, `locale`, `timezone`, `signed_up_at`,
`company`, `companies` (up to 50 more), `attributes`. The camelCase names of the JavaScript SDK are
accepted too. Anything else raises `IdentityError` with a stable `code`
(`user_field_unknown`, `attribute_key_invalid`, `secret_missing`, ...).

### A token endpoint for long sessions

The messenger can fetch fresh tokens itself:

```python
from dimmi import sign_identity_token, token_response, messenger_snippet

@app.get("/dimmi/token")
def dimmi_token(request):
    user = current_user(request)
    body, headers = token_response(sign_identity_token({"id": user.id, "email": user.email}) if user else None)
    return Response(body, status_code=200, headers=headers)

html = messenger_snippet("wgt_...", "https://trydimmi.com", identity_url="/dimmi/token")
```

## Webhooks

```python
from dimmi import Webhook, WebhookVerificationError

webhook = Webhook(os.environ["DIMMI_WEBHOOK_SECRET"])  # whsec_...

@app.post("/dimmi/webhook")
async def receive(request: Request):
    try:
        event = webhook.verify(await request.body(), request.headers)
    except WebhookVerificationError:
        return Response(status_code=400)
    if event.type == "conversation.created":
        handle(event.data["object"])
    return Response(status_code=204)
```

`WebhookEvent` has `id`, `type`, `created_at`, `workspace_id`, `data`,
`actor`, `test` and `raw`. Verify the raw body bytes, before any JSON
parsing. Signatures follow [Standard Webhooks](https://www.standardwebhooks.com).

## Regenerating after API changes

`scripts/generate.sh` is the one entry point. It takes a spec file or
URL. With no argument it reads the committed snapshot
`tests/contracts/api_v1.openapi.json` at the repo root, or fetches
`http://localhost:8080/api/v1/openapi.json` when the snapshot is absent.

```sh
cd sdk/python
scripts/generate.sh                                              # repo snapshot
scripts/generate.sh ../../tests/contracts/api_v1.openapi.json    # explicit file
scripts/generate.sh http://localhost:8080/api/v1/openapi.json    # running server

python -m venv .venv && .venv/bin/pip install -e '.[test]'
.venv/bin/pytest -q
```

`src/dimmi/_generated` is never committed (.gitignore); run `make sdk-generate` after cloning and after the API changes. The wheel and sdist still ship it (`[tool.hatch.build] artifacts`), and the release generates it before building.
The script needs `uv` or `python3`.

- The generator is pinned to openapi-python-client 0.29.0. Later
  releases emit `httpx2` and `typing.Self`, which drop httpx and 3.10.
- ruff formats the output with Python 3.10 as the target.
- dimmi serves OpenAPI 3.1, which 0.29.0 reads without changes.
- A small preprocessing step pins `servers` to `/api/v1` so generated
  paths stay relative. Add spec fixes there if the generator ever chokes.
- Never break public names. When the spec drops or renames a generated
  model, add a shim to `scripts/compat/models/`. The script copies it
  back in and exports it from `dimmi._generated.models`.

## Development

```sh
python -m venv .venv && .venv/bin/pip install -e '.[test]'
.venv/bin/pytest
```

## Contributing

This package is developed in [dimmihq/dimmi](https://github.com/dimmihq/dimmi/tree/main/sdk/python). Pull requests are welcome there; start with [CONTRIBUTING.md](https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md).

<br>

<p align="center">
  <a href="https://trydimmi.com/?utm_source=pypi&utm_medium=readme&utm_content=banner">
    <img alt="dimmi: the open customer support platform. Open source and MIT licensed, on dimmi Cloud or your own server." src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/banner.webp" width="100%">
  </a>
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=pypi&utm_medium=readme&utm_content=footer"><b>Start free</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=pypi&utm_medium=readme&utm_content=footer"><b>Self-host it</b></a> ·
  <a href="https://trydimmi.com/docs/?utm_source=pypi&utm_medium=readme&utm_content=footer">Docs</a> ·
  <a href="https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md">Contributing</a> ·
  <a href="https://github.com/dimmihq/dimmi/blob/main/SECURITY.md">Security</a>
</p>
