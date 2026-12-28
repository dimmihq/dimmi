<p align="center">
  <a href="https://trydimmi.com/?utm_source=github&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">The dimmi SDKs</h3>

<p align="center">
  Put the dimmi messenger in any app, sign in your users,<br>
  and call the REST API from JavaScript, Go, PHP or Python.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=github&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=github&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://github.com/dimmihq/dimmi/actions/workflows/contracts.yml"><img alt="Contract checks" src="https://img.shields.io/github/actions/workflow/status/dimmihq/dimmi/contracts.yml?branch=main&label=contracts&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://github.com/dimmihq/dimmi/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/dimmihq/dimmi?label=release&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://github.com/dimmihq/dimmi/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-00BC7D?style=for-the-badge&labelColor=002C22"></a>
</p>

<p align="center">
  <a href="https://trydimmi.com/?utm_source=github&utm_medium=readme&utm_content=nav">Website</a> ·
  <a href="https://trydimmi.com/docs/developers/messenger/install/?utm_source=github&utm_medium=readme&utm_content=nav">Docs</a> ·
  <a href="https://trydimmi.com/docs/api-reference/?utm_source=github&utm_medium=readme&utm_content=nav">API reference</a> ·
  <a href="https://github.com/dimmihq/dimmi">Main repository</a> ·
  <a href="https://github.com/dimmihq/dimmi/issues/new">Report a bug</a>
</p>

<p align="center">
  If dimmi looks useful to you, <a href="https://github.com/dimmihq/dimmi">give it a star</a>. It helps other teams find the project.
</p>

## Messenger and TypeScript packages

| Package                     | For                                                                                    |
| --------------------------- | -------------------------------------------------------------------------------------- |
| [`@dimmi/browser`](browser) | Any web page. Loader plus typed API, no framework, ~1.2 kB gzipped.                    |
| [`@dimmi/react`](react)     | React 18 and 19: `<DimmiProvider>`, `useDimmi()`, `useUnreadCount()`, `<DimmiButton>`. |
| [`@dimmi/nextjs`](nextjs)   | Next.js 14 and 15, with identity signed in a server action and auth adapters.          |
| [`@dimmi/vue`](vue)         | Vue 3 and Nuxt 3: `createDimmi()` plugin, `useDimmi()`, `useUnreadCount()`.            |
| [`@dimmi/angular`](angular) | Angular 17+: `provideDimmi()`, `DimmiService`. SSR-safe.                               |
| [`@dimmi/svelte`](svelte)   | Svelte and SvelteKit: `initDimmi()`, `unreadCount` store, `use:dimmiAction`.           |
| [`@dimmi/server`](server)   | Signing identity tokens on any JS server; Express and Hono helpers.                    |
| [`@dimmi/api`](api)         | Typed REST client: openapi-fetch over generated types, retries, pagination.            |

Every browser package is a thin wrapper over `@dimmi/browser`, which drives the messenger's `Dimmi(...)` commands. All of them do nothing during server rendering. Backend SDKs for other languages live beside these.

## Backend SDKs

| Package | For |
| --- | --- |
| [`github.com/dimmihq/dimmi-go`](go) | Go 1.22+: REST client (oapi-codegen), identity tokens, webhook verification. |
| [`dimmi/dimmi-php`](php) | PHP 8.2+: Guzzle client over a generated operation table, identity tokens, webhooks. |
| [`dimmi/dimmi-laravel`](laravel) | Laravel 10, 11, 12: `Dimmi::` facade, `@dimmiMessenger`, webhook route and events, `dimmi:install`, `dimmi:test`. |
| [`dimmi-sdk`](python) (PyPI, `import dimmi`) | Python 3.10+: httpx client (openapi-python-client), identity tokens, webhooks. |

Each backend SDK sends the token and `Dimmi-Workspace` header, retries 429 and 503 after `Retry-After`, sends an `Idempotency-Key` with every POST, walks cursor and numbered pages, and raises typed errors from `{code, message, errors}`. Identity tokens follow `@dimmi/server` exactly. Webhooks are verified with the official Standard Webhooks libraries.

## Install in two steps

1. Add the messenger with your framework's package and your app id (`wgt_...`, Settings > Messenger) and host.
2. To verify signed-in users, sign a token on your server with `@dimmi/server` (or `@dimmi/nextjs/server`) and pass a function answering it as `identity`.

## Develop

```sh
pnpm sdk:build      # builds every package into sdk/*/dist (ESM, CJS, types)
pnpm sdk:test       # unit tests (vitest, jsdom)
pnpm sdk:generate   # regenerates sdk/api from tests/contracts/api_v1.openapi.json
pnpm exec tsc --noEmit -p tsconfig.sdk.json
```

`scripts/build-sdk.ts` bundles with vite, every import external, and fails when a bundle imports a package its `package.json` does not list.

## Regenerating after API changes

Of the JavaScript packages only `@dimmi/api` has a generated layer (`sdk/api/src/schema.ts`, `sdk/api/src/paging.ts`). Neither is committed: both are gitignored and produced from `tests/contracts/api_v1.openapi.json` by `make sdk-generate`, which also generates the Go, PHP and Python layers. Run it after cloning and after every contract change; never hand-edit generated code.

```sh
make sdk-generate && pnpm sdk:build api && pnpm sdk:test
```

## Compatibility

`COMPATIBILITY.md` lists the framework versions each package was built and run in.

## Compatibility rules

Public exports and options are never removed or renamed. Deprecate with a JSDoc `@deprecated` and keep the old name working.

## Regenerating a backend client

Regenerate a backend client after API changes (default spec: `tests/contracts/api_v1.openapi.json`):

```sh
cd sdk/go && scripts/generate.sh && go test ./...
cd sdk/php && bin/generate && vendor/bin/phpunit
cd sdk/python && scripts/generate.sh && .venv/bin/pytest   # see sdk/python/README.md for the venv
```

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
