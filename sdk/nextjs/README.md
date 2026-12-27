<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">The dimmi messenger for Next.js</h3>

<p align="center">
  For the app router in Next.js 14 and 15, with signed-in users verified through a server action.<br>
  It re-exports everything in <code>@dimmi/react</code>.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://www.npmjs.com/package/@dimmi/nextjs"><img alt="Latest version" src="https://img.shields.io/npm/v/@dimmi/nextjs?label=npm&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://www.npmjs.com/package/@dimmi/nextjs"><img alt="Next.js 14 and 15" src="https://img.shields.io/badge/Next.js-14%20and%2015-00BC7D?style=for-the-badge&labelColor=002C22"></a>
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
npm install @dimmi/nextjs
```

## Usage

```ts
// dimmi.config.ts
import { defineDimmi } from "@dimmi/nextjs/config";
import { clerk } from "@dimmi/nextjs/clerk"; // or authjs, supabase, better-auth, or your own identify

export default defineDimmi({ identify: clerk() });
```

```ts
// app/actions.ts
"use server";
import { identityToken } from "@dimmi/nextjs/server";
import config from "@/dimmi.config";

export async function dimmiIdentity() {
  return identityToken(config);
}
```

```tsx
// app/layout.tsx
import { DimmiProvider } from "@dimmi/nextjs";
import { dimmiIdentity } from "./actions";

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>
        <DimmiProvider appId="wgt_..." host="https://dimmi.example.com" identity={dimmiIdentity}>
          {children}
        </DimmiProvider>
      </body>
    </html>
  );
}
```

`<Dimmi appId host identity />` is the same without children. In client components use `useDimmi()`, `useUnreadCount()` and `<DimmiButton>`. After signing someone in or out without a page load, call `refreshDimmiIdentity()`; on sign-out, `dimmiLogout()`.

Set `DIMMI_IDENTITY_SECRET` on the server; `DIMMI_IDENTITY_KID` is optional for it (required with `DIMMI_IDENTITY_PRIVATE_KEY`). Pages-router apps use `createPagesHandler(config)`; route handlers `createTokenRoute(config)`.

## Contributing

This package is developed in [dimmihq/dimmi](https://github.com/dimmihq/dimmi/tree/main/sdk/nextjs). Pull requests are welcome there; start with [CONTRIBUTING.md](https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md).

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
