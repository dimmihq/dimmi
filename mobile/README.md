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

For Android, start an emulator and run `pnpm android`.

## Choose a server

The app signs in to dimmi Cloud (`trydimmi.com`), so what you send there reaches real conversations.

To use another server, tap the server's name at the bottom of the login screen and enter its address. A local dimmi is `localhost:8080` in the iPhone simulator and `10.0.2.2:8080` in the Android emulator.

You sign in with a code sent to your email, then your second factor if you have one. If your company requires single sign-on, the app opens it in a browser.

On a server older than the app, ticket numbers and SLA times are missing. If it also uses a captcha, ask for the code on its website and enter it in the app.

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

`ios/` and `android/` are generated from `app.json`. Change that file instead of them.
