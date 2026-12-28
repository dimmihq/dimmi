<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">The dimmi messenger for any web page</h3>

<p align="center">
  A typed loader and API with no framework: about 1.2 kB gzipped, zero dependencies,<br>
  and safe to import during server rendering.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://www.npmjs.com/package/@dimmi/browser"><img alt="Latest version" src="https://img.shields.io/npm/v/@dimmi/browser?label=npm&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://www.npmjs.com/package/@dimmi/browser"><img alt="gzipped 1.2 kB" src="https://img.shields.io/badge/gzipped-1.2%20kB-00BC7D?style=for-the-badge&labelColor=002C22"></a>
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
npm install @dimmi/browser
```

## Usage

```ts
import { loadDimmi } from "@dimmi/browser";

const dimmi = loadDimmi({
  appId: "wgt_...", // Settings > Messenger
  host: "https://dimmi.example.com", // your dimmi host, cloud or self-hosted
  identity: async () => (await (await fetch("/api/dimmi/token")).json()).token,
});

dimmi.show();
dimmi.showNewMessage("I need help with billing");
dimmi.update({ appearance: { position: "left", primary_color: "#0f766e" } });
dimmi.identify(); // after your app signs someone in without a page load
dimmi.shutdown(); // on sign-out
```

`loadDimmi` adds `<host>/widget/v1/loader.js` once. Calls made before it loads wait in the same queue the paste-in snippet uses. A second `loadDimmi` call adds no second script.

## Options

| Option        | What it does                                                                                |
| ------------- | ------------------------------------------------------------------------------------------- |
| `appId`       | The messenger's app id, `wgt_...`. Required.                                                |
| `host`        | Where dimmi runs. Required. Self-hosted installs use their own address.                     |
| `apiBase`     | Where the messenger's API calls go, when not `host` (a proxy).                              |
| `nonce`       | CSP nonce for the loader. The messenger passes it on to every script it loads.             |
| `identity`    | Function answering the signed-in user's token from `@dimmi/server`, or `null`.              |
| `identityUrl` | A URL answering `{"token": "<jwt>"}` or `{"token": null}`, instead of `identity`.           |
| `settings`    | Messenger settings applied at boot, like `update()` takes.                                  |

## Client

| Method                           | Messenger command                                                           |
| -------------------------------- | --------------------------------------------------------------------------- |
| `show()` / `hide()` / `toggle()` | `open` / `close` / `toggle`                                                 |
| `showNewMessage(text?)`          | `ask` (or `open` without text)                                              |
| `update(settings)`               | `update`                                                                    |
| `identify(source?)`              | `identify`                                                                  |
| `shutdown()`                     | `logout`                                                                    |
| `trackEvent(name, metadata?)`    | `track`                                                                     |
| `onUnreadCountChange(fn)`        | listens for the `dimmi:unread` window event; returns an unsubscribe         |
| `page()`                         | route-change hook; the messenger already notices address changes on its own |
| `command(name, ...args)`         | any raw `Dimmi(...)` command                                                |
| `ready`                          | resolves when the loader script loaded, rejects when it was blocked         |

`getDimmi()` answers the client for a messenger loaded by the paste-in snippet. `dimmi(name, ...args)` sends one raw command.

`trackEvent` sends the event from the visitor's browser once they have a session (it waits until then). The workspace accepts only event names switched on for the messenger in Settings > Attributes, unless "Accept any event from the messenger" is on; other names log `event_not_allowed`. Browser events can be forged, so record anything a rule must trust server-side with `@dimmi/api` (`POST /contact-events`).

`onUnreadCountChange` fires once at boot and whenever the visitor's unread total changes.

## Server rendering

Every function does nothing when `window` is missing, so importing and calling them on a server is safe.

## Contributing

This package is developed in [dimmihq/dimmi](https://github.com/dimmihq/dimmi/tree/main/sdk/browser). Pull requests are welcome there; start with [CONTRIBUTING.md](https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md).

### Regenerating after API changes

This package has no generated layer. It follows the messenger's `Dimmi(...)` commands in `resources/widget/core.ts`. `pnpm sdk:generate` regenerates every generated SDK file in this repo.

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
