<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">The dimmi messenger for React</h3>

<p align="center">
  A provider, hooks and a button for React 18 and 19.<br>
  Safe with server rendering: the messenger loads in an effect, never during render.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://www.npmjs.com/package/@dimmi/react"><img alt="Latest version" src="https://img.shields.io/npm/v/@dimmi/react?label=npm&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://www.npmjs.com/package/@dimmi/react"><img alt="React 18 and 19" src="https://img.shields.io/badge/React-18%20and%2019-00BC7D?style=for-the-badge&labelColor=002C22"></a>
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
npm install @dimmi/react
```

## Usage

```tsx
import { DimmiButton, DimmiProvider, useDimmi, useUnreadCount } from "@dimmi/react";

const identity = async () => (await (await fetch("/api/dimmi/token")).json()).token;

export function App() {
  return (
    <DimmiProvider appId="wgt_..." host="https://dimmi.example.com" identity={identity}>
      <Help />
    </DimmiProvider>
  );
}

function Help() {
  const dimmi = useDimmi();
  const unread = useUnreadCount();
  return (
    <>
      <DimmiButton>Chat with us ({unread})</DimmiButton>
      <button onClick={() => dimmi.shutdown()}>Sign out</button>
    </>
  );
}
```

## API

- `<DimmiProvider {...options}>`: loads the messenger once and shares its client. Options are those of `@dimmi/browser`. Keep `identity` and `settings` stable (`useCallback`, `useMemo`, or module scope); a new one is sent again.
- `<Dimmi {...options} />`: the provider without children.
- `useDimmi()`: the typed client (`show`, `hide`, `toggle`, `showNewMessage`, `update`, `identify`, `shutdown`, `trackEvent`, `page`, `onUnreadCountChange`). Works outside a provider too.
- `useUnreadCount()`: the visitor's unread count.
- `useTrackPage(key)`: calls `page()` when `key` (your router's pathname) changes.
- `<DimmiButton action="open" | "toggle" | "new" message?>`: a plain `<button>`.

The bundle starts with `"use client"`, so it works from Next.js server components. For Next.js, `@dimmi/nextjs` adds server-signed identity.

## Contributing

This package is developed in [dimmihq/dimmi](https://github.com/dimmihq/dimmi/tree/main/sdk/react). Pull requests are welcome there; start with [CONTRIBUTING.md](https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md).

### Regenerating after API changes

This package has no generated layer; it wraps `@dimmi/browser`. `pnpm sdk:generate` regenerates every generated SDK file in this repo.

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
