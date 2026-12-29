# dimmi on Brimble

A Brimble template is one [`brimble.toml`](brimble.toml) plus a description, sent from **Templates → Create → Submit template**. Brimble reviews each one before it is listed.

Brimble's format has no place for generated or asked-for values, so these variables of the `dimmi` service are left out of the file:

| Variable | Value |
| --- | --- |
| `DIMMI_INSTALL__OWNER__EMAIL` | Asked of the person deploying |
| `DIMMI_INSTALL__OWNER__PASSWORD` | Generated, 10 characters or more |
| `DATABASE_APP_PASSWORD` | Generated, letters and digits only, because it becomes part of a URL |
| `DIMMI_APP__KEY` | Generated: `base64:` followed by 32 random bytes in base64. dimmi refuses any other form |
| `DIMMI_APP__URL` | `{{@dimmi.BRIMBLE_PUBLIC_URL}}` |

To test the file, use the Pro plan, because smaller plans refuse a Docker image in a file of your own. Choose **Create → Create project → brimble.toml**, upload it, and set the five variables under **Secrets** of `dimmi`. `openssl rand -base64 32` makes the part of the key after `base64:`.

The template needs PostgreSQL 18 and an administrator who may install the `vector` extension. Brimble's managed database gives both.

`DIMMI_INSTALL__ON_SERVE` works from v0.3.21.

A volume cannot hold the app key: Brimble mounts it as root, and dimmi runs as another user.

Brimble's log viewer adds `"}` to the end of a link, so a sign-in link clicked there fails. Copy the link without those two characters.
