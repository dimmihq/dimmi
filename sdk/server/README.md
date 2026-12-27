<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">Verified users in the dimmi messenger</h3>

<p align="center">
  Sign identity tokens on your server, so the messenger knows who is signed in.<br>
  Runs on Node 20+, Bun, Deno, workers and Vercel edge, with no dependencies.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://www.npmjs.com/package/@dimmi/server"><img alt="Latest version" src="https://img.shields.io/npm/v/@dimmi/server?label=npm&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://www.npmjs.com/package/@dimmi/server"><img alt="Node 20+" src="https://img.shields.io/badge/Node-20%2B-00BC7D?style=for-the-badge&labelColor=002C22"></a>
  <a href="https://github.com/dimmihq/dimmi/blob/main/LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-00BC7D?style=for-the-badge&labelColor=002C22"></a>
</p>

<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=nav">Website</a> ·
  <a href="https://trydimmi.com/docs/developers/messenger/install/?utm_source=npm&utm_medium=readme&utm_content=nav">Docs</a> ·
  <a href="https://trydimmi.com/docs/api-reference/?utm_source=npm&utm_medium=readme&utm_content=nav">API reference</a> ·
  <a href="https://github.com/dimmihq/dimmi/tree/main/sdk">All SDKs</a> ·
  <a href="https://github.com/dimmihq/dimmi/issues/new">Report a bug</a>
</p>

<p align="center">
  If dimmi looks useful to you, <a href="https://github.com/dimmihq/dimmi">give it a star</a>. It helps other teams find the project.
</p>

## Install

```sh
npm install @dimmi/server
```

## Usage

Set `DIMMI_IDENTITY_SECRET` from Settings > Identity verification. `DIMMI_IDENTITY_KID` is optional for that HS256 secret: without it dimmi tries each of your secrets. For RS256, ES256 or EdDSA set `DIMMI_IDENTITY_PRIVATE_KEY` and `DIMMI_IDENTITY_KID` (required) instead.

Map your user to the fields dimmi knows: `id`, `email`, `emailVerified`, `name`, `phone`, `phoneVerified`, `avatarUrl`, `locale`, `timezone`, `signedUpAt`, `company`, `companies` (up to 50 more) and `attributes`. Anything else goes under `attributes`, with snake_case keys that start with a letter; any other field throws `user_field_unknown`, so never pass your user object as is.

```ts
import { createIdentityHandler, signIdentityToken } from "@dimmi/server";

const token = await signIdentityToken({ id: user.id, email: user.email, name: user.name });

// identify reads your session and returns a user or null.
async function identify(request: Request) {
  const user = await currentUser(request);
  return user ? { id: user.id, email: user.email, name: user.name, attributes: { plan: user.plan } } : null;
}

// A Fetch handler for GET /api/dimmi/token: (request: Request) => Promise<Response>.
const handler = createIdentityHandler(identify);
```

Next.js route handlers, Workers (`fetch(request)`), Bun (`Bun.serve({ fetch: handler })`) and Deno (`Deno.serve(handler)`) call it with a `Request`, so they take it as is:

```ts
// Next.js, app/api/dimmi/token/route.ts
export const GET = handler;
```

The other frameworks hand over an event or context, so pass its request:

```ts
// SvelteKit, src/routes/api/dimmi/token/+server.ts
export const GET = ({ request }) => handler(request);

// Astro, src/pages/api/dimmi/token.ts
export const GET = ({ request }) => handler(request);

// Remix and React Router resource routes: loader args carry the request
export const loader = ({ request }) => handler(request);

// Nuxt (h3), server/api/dimmi/token.get.ts
import { toWebRequest } from "h3";
export default defineEventHandler((event) => handler(toWebRequest(event)));
```

Express and Hono have their own adapters:

```ts
import { dimmiIdentity } from "@dimmi/server/express";
app.get(
  "/api/dimmi/token",
  dimmiIdentity((req) => (req.user ? { id: req.user.id, email: req.user.email, name: req.user.name } : null)),
);

import { dimmiIdentity as honoIdentity } from "@dimmi/server/hono";
app.get(
  "/api/dimmi/token",
  honoIdentity((c) => {
    const user = c.get("user");
    return user ? { id: user.id, email: user.email, name: user.name } : null;
  }),
);
```

The browser packages take the token through their `identity` option, or `identityUrl` pointed at that route.

## Contributing

This package is developed in [dimmihq/dimmi](https://github.com/dimmihq/dimmi/tree/main/sdk/server). Pull requests are welcome there; start with [CONTRIBUTING.md](https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md).

### Regenerating after API changes

This package has no generated layer. `pnpm sdk:generate` regenerates every generated SDK file in this repo.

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
