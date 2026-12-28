<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">The dimmi REST API, typed for TypeScript</h3>

<p align="center">
  <a href="https://openapi-ts.dev/openapi-fetch/">openapi-fetch</a> over types <a href="https://openapi-ts.dev">openapi-typescript</a> generates from the API's OpenAPI document.<br>
  Runs anywhere <code>fetch</code> does: Node 20+, Bun, Deno, workers and browsers.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://www.npmjs.com/package/@dimmi/api"><img alt="Latest version" src="https://img.shields.io/npm/v/@dimmi/api?label=npm&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://www.npmjs.com/package/@dimmi/api"><img alt="Node 20+" src="https://img.shields.io/badge/Node-20%2B-00BC7D?style=for-the-badge&labelColor=002C22"></a>
  <a href="https://github.com/dimmihq/dimmi/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-00BC7D?style=for-the-badge&labelColor=002C22"></a>
</p>

<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=nav">Website</a> ·
  <a href="https://trydimmi.com/docs/developers/sdks/typescript/?utm_source=npm&utm_medium=readme&utm_content=nav">Docs</a> ·
  <a href="https://trydimmi.com/docs/api-reference/?utm_source=npm&utm_medium=readme&utm_content=nav">API reference</a> ·
  <a href="https://github.com/dimmihq/dimmi/tree/main/sdk">All SDKs</a> ·
  <a href="https://github.com/dimmihq/dimmi/issues/new">Report a bug</a>
</p>

<p align="center">
  If dimmi looks useful to you, <a href="https://github.com/dimmihq/dimmi">give it a star</a>. It helps other teams find the project.
</p>

## Install

```sh
npm install @dimmi/api
```

## Usage

```ts
import { createDimmiApi, paginate, unwrap } from "@dimmi/api";

const api = createDimmiApi({
  host: "https://dimmi.example.com", // or baseUrl: "https://.../api/v1"
  token: process.env.DIMMI_TOKEN!, // a personal or app access token
  workspace: "ws_...", // optional: a token works in its own workspace; sent as Dimmi-Workspace
  autoIdempotency: true, // Idempotency-Key on every POST
});

const { data, error } = await api.GET("/contacts/{contact}", { params: { path: { contact: "ct_..." } } });

const created = await unwrap(api.POST("/contacts", { body: { email: "ada@example.com" } }));

for await (const contact of paginate(api, "/contacts", { params: { query: { limit: "100" } } })) {
  console.log(contact.email);
}
```

## What it adds to openapi-fetch

- `Authorization: Bearer <token>` on every call, and `Dimmi-Workspace` when `workspace` is set. A token works in its own workspace; naming another is refused.
- 429 answers are retried after `Retry-After` (seconds or a date); `maxRetries` (3) and `maxRetryDelay` (30 s) tune it.
- `autoIdempotency` adds an `Idempotency-Key` to POSTs; retries reuse it. Only [some endpoints](https://trydimmi.com/docs/developers/api/idempotency/) read the key. Pass your own per call with `headers: { "Idempotency-Key": key }`.
- `paginate(api, path, init)` walks every item; `pages()` every page. Lists page by `cursor` (`meta.next_cursor`), by `after`, or by `offset` (`meta.total`), whichever the endpoint uses.
- `unwrap(call)` answers `data` or throws a `DimmiApiError` with `status`, `code`, `errors`.
- Types: `paths`, `operations`, `components`, and `Schemas` (`Schemas["Contact"]`).

## Contributing

This package is developed in [dimmihq/dimmi](https://github.com/dimmihq/dimmi/tree/main/sdk/api). Pull requests are welcome there; start with [CONTRIBUTING.md](https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md).

### Regenerating after API changes

The generated files are `src/schema.ts` (types) and `src/paging.ts` (how each list pages). Neither is committed (.gitignore): `make sdk-generate` writes them from the committed contract, and `pnpm sdk:build`, `pnpm sdk:test` and `pnpm typecheck` write them first when they are missing. `make sdk-check` generates, builds and tests every SDK.

```sh
pnpm sdk:generate                                        # from tests/contracts/api_v1.openapi.json
node sdk/api/scripts/generate.ts http://localhost:8080/api/v1/openapi.json   # from a running server
pnpm sdk:build api
```

The generator runs openapi-typescript through `pnpm dlx` with TypeScript 5, because the repo's TypeScript 7 has no compiler API.

<br>

<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=banner">
    <img alt="dimmi: the open customer support platform. Open source and MIT licensed, on dimmi Cloud or your own server." src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/banner.webp" width="100%">
  </a>
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=npm&utm_medium=readme&utm_content=footer"><b>Start free</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=npm&utm_medium=readme&utm_content=footer"><b>Self-host it</b></a> ·
  <a href="https://trydimmi.com/docs/?utm_source=npm&utm_medium=readme&utm_content=footer">Docs</a> ·
  <a href="https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md">Contributing</a> ·
  <a href="https://github.com/dimmihq/dimmi/blob/main/SECURITY.md">Security</a>
</p>
