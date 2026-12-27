<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">The dimmi messenger for Angular</h3>

<p align="center">
  <code>provideDimmi()</code> and an injectable <code>DimmiService</code> for Angular 17 and later.<br>
  Safe with server rendering: the messenger loads only on the browser platform.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://www.npmjs.com/package/@dimmi/angular"><img alt="Latest version" src="https://img.shields.io/npm/v/@dimmi/angular?label=npm&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://www.npmjs.com/package/@dimmi/angular"><img alt="Angular 17+" src="https://img.shields.io/badge/Angular-17%2B-00BC7D?style=for-the-badge&labelColor=002C22"></a>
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
npm install @dimmi/angular
```

## Usage

```ts
// app.config.ts
import { provideDimmi } from "@dimmi/angular";

export const appConfig: ApplicationConfig = {
  providers: [provideDimmi({ appId: "wgt_...", host: "https://dimmi.example.com" })],
};
```

```ts
import { Component, inject } from "@angular/core";
import { DimmiService } from "@dimmi/angular";

@Component({
  selector: "app-help",
  standalone: true,
  template: `<button (click)="dimmi.show()">Chat with us ({{ dimmi.unreadCount() }})</button>`,
})
export class HelpComponent {
  readonly dimmi = inject(DimmiService);
}
```

## API

- `provideDimmi(options)`: provides `DimmiService` and loads the messenger at startup in the browser. Options are those of `@dimmi/browser`.
- `DimmiService`: `show`, `hide`, `toggle`, `showNewMessage`, `update`, `identify`, `shutdown`, `trackEvent`, `page`, `command`, `ready`, and `unreadCount`, a signal. On the server every method does nothing.
- `DIMMI_OPTIONS`: the injection token holding the options.

With SSR, sign identity tokens in `server.ts` with `@dimmi/server/express`:

```ts
import { dimmiIdentity } from "@dimmi/server/express";
app.get(
  "/api/dimmi/token",
  // Map your user to the fields @dimmi/server knows; any other field throws user_field_unknown.
  dimmiIdentity((req) => (req.user ? { id: req.user.id, email: req.user.email, name: req.user.name } : null)),
);
```

The package ships plain ES modules with no decorators, so it needs no Angular compiler step.

## Contributing

This package is developed in [dimmihq/dimmi](https://github.com/dimmihq/dimmi/tree/main/sdk/angular). Pull requests are welcome there; start with [CONTRIBUTING.md](https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md).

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
