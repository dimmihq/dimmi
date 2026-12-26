# dimmi for iPhone and Android

The app support staff answer customers from. Built with Expo and React Native.

## Run it in the iPhone simulator

You need a Mac with Xcode 26.4 or later, Node 22.13 or later, and pnpm.

```sh
cd mobile
pnpm install
pnpm ios
```

The first build takes several minutes. After that, `pnpm start` opens the app you already built.

- **Expo Go can't run it.** The app has native parts Expo Go lacks, such as dictation.
- **Dictation needs a real iPhone.** The simulator's transcriber often doesn't work. Run `pnpm ios --device` with a phone plugged in.

- **Calls ring inside the app in the simulator.** A real iPhone rings on its own call screen, also when it is locked.

For Android, start an emulator and run `pnpm android`.

## Choose a server

The app signs in to dimmi Cloud (`trydimmi.com`), so what you send there reaches real conversations.

To use another server, tap the server's name at the bottom of the login screen and enter its address. A local dimmi is `localhost:8080` in the iPhone simulator and `10.0.2.2:8080` in the Android emulator.

You sign in with a code sent to your email, or with **Use a password** under it, then your second factor if you have one. If your company requires single sign-on, the app opens it in a browser.

On a server older than the app, ticket numbers and SLA times are missing. If it also uses a captcha, ask for the code on its website and enter it in the app.

## Notifications and calls

A dimmi server encrypts each push for one phone and posts it to a relay at `trydimmi.com`, which passes it on to Apple or Google without being able to read it. Self-hosted servers use the same relay, so they have nothing to set up.

- **`modules/push`** keeps the phone's keys and opens pushes.
- **`targets/notifications`** is the iPhone extension that opens a notification before it shows.
- **`expo-callkit-telecom`** shows the phone's call screen. Our patch in `patches/` lets it open encrypted calls, and rings once when a push and the open app both announce a call.

Pushes arrive once the relay has Apple's and Google's keys: `DIMMI_PHONE_PUSH__*` in `dimmi.example.yaml`.

## Check your changes

```sh
make mobile-check   # types, tests and both bundles
pnpm lint           # from the repository's root
```

## Find your way around

| Folder         | What it holds                                     |
| -------------- | ------------------------------------------------- |
| `src/app`      | One file per screen, by its route                 |
| `src/features` | What screens are made of, by subject              |
| `src/lib`      | The API client, session, realtime and plain logic |
| `src/ui`       | Buttons, rows, bars and sheets in dimmi's look    |
| `modules`      | Our own native code                               |
| `targets`      | iPhone extensions that ship inside the app        |

`ios/` and `android/` are generated from `app.json`. Change that file instead of them.
