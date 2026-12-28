<p align="center">
  <a href="https://trydimmi.com/?utm_source=npm&utm_medium=readme&utm_content=logo">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-dark.svg">
      <img alt="dimmi" src="https://raw.githubusercontent.com/dimmihq/dimmi/main/.github/assets/dimmi-logo-light.svg" width="260">
    </picture>
  </a>
</p>

<h3 align="center">The dimmi messenger for Vue and Nuxt</h3>

<p align="center">
  A plugin and composables for Vue 3 and Nuxt 3.<br>
  The messenger loads only in the browser.
</p>

<p align="center">
  <a href="https://trydimmi.com/signup?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Start free on dimmi Cloud</b></a> ·
  <a href="https://trydimmi.com/docs/self-hosting/?utm_source=npm&utm_medium=readme&utm_content=hero_cta"><b>Self-host for $0</b></a>
</p>

<p align="center">
  <a href="https://www.npmjs.com/package/@dimmi/vue"><img alt="Latest version" src="https://img.shields.io/npm/v/@dimmi/vue?label=npm&style=for-the-badge&labelColor=002C22&color=00BC7D"></a>
  <a href="https://www.npmjs.com/package/@dimmi/vue"><img alt="Vue 3" src="https://img.shields.io/badge/Vue-3-00BC7D?style=for-the-badge&labelColor=002C22"></a>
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
npm install @dimmi/vue
```

## Vue

```ts
import { createDimmi } from "@dimmi/vue";

createApp(App)
  .use(createDimmi({ appId: "wgt_...", host: "https://dimmi.example.com" }))
  .mount("#app");
```

```vue
<script setup lang="ts">
import { useDimmi, useUnreadCount } from "@dimmi/vue";
const dimmi = useDimmi();
const unread = useUnreadCount();
</script>

<template>
  <button @click="dimmi.show()">Chat with us ({{ unread }})</button>
</template>
```

## Nuxt

Register the plugin as client-only, in `plugins/dimmi.client.ts`:

```ts
import { createDimmi } from "@dimmi/vue";

export default defineNuxtPlugin((nuxtApp) => {
  nuxtApp.vueApp.use(createDimmi({ appId: "wgt_...", host: "https://dimmi.example.com" }));
});
```

Components may call `useDimmi()` during server rendering; it answers a client that does nothing there. Sign tokens in a server route with `@dimmi/server`:

```ts
// server/routes/dimmi-token.ts
import { signIdentityToken } from "@dimmi/server";

export default defineEventHandler(async (event) => {
  const user = event.context.user; // your session
  return { token: user ? await signIdentityToken({ id: user.id, email: user.email }) : null };
});
```

## API

- `createDimmi(options)`: the plugin. Options are those of `@dimmi/browser`. Also sets `this.$dimmi`.
- `useDimmi()`: the typed client.
- `useUnreadCount()`: a `Ref<number>`, unsubscribed when the component unmounts.
- `DimmiKey`: the injection key.

## Contributing

This package is developed in [dimmihq/dimmi](https://github.com/dimmihq/dimmi/tree/main/sdk/vue). Pull requests are welcome there; start with [CONTRIBUTING.md](https://github.com/dimmihq/dimmi/blob/main/CONTRIBUTING.md).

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
