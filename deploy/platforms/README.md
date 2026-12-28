# Hosting platforms

What dimmi's one-click installs on other companies' platforms are made from. On a server of your own, use [`deploy/selfhost`](../selfhost) instead.

| Platform | Source | Where the listing lives |
| --- | --- | --- |
| Any Compose host | [`compose.yaml`](compose.yaml) | [Docs](https://trydimmi.com/docs/self-hosting/hosting-platforms/) |
| Easypanel | [`compose.yaml`](compose.yaml), read at a release tag | `templates/dimmi` in [easypanel-io/templates](https://github.com/easypanel-io/templates) |
| TrueNAS | Its own Compose template, same settings | `ix-dev/community/dimmi` in [truenas/apps](https://github.com/truenas/apps) |
| Railway | [`railway`](railway) | The [published template](https://railway.com/deploy/dimmi), made from a Railway project |
| Brimble | [`brimble`](brimble) | A template Brimble reviews |
| DigitalOcean | [`digitalocean`](digitalocean) | A Droplet image submitted in the Vendor Portal |

`dimmi install` does the work that needs no terminal: it prepares PostgreSQL, migrates, and creates the first account. A platform that can only start the image sets `DIMMI_INSTALL__ON_SERVE`, and the app does the same work before it serves. Its settings are in `framework/foundation/commands_install.go` and `config/install.go`.

Two rules for every template:

- **The app connects as `dimmi_app`.** Row-level security does not hold back the PostgreSQL administrator, so only `install` may use that address.
- **Keep the app key.** It encrypts secrets in the database. Either the platform makes it once, or `DIMMI_APP__KEY_AUTO_GENERATE` keeps it on the files volume.

The files here run from the first release that has `dimmi install`. Easypanel and others read `compose.yaml` at a release tag, so keep its path and the names of its settings.
