/*
 * dimmi on Railway: the app, PostgreSQL with pgvector, Valkey and a bucket.
 *
 * Railway templates have no file format of their own. Applying this file
 * makes a project, and the template is generated from that project; the
 * README beside this folder has the steps.
 *
 * `dimmi install` runs before each deploy goes live. It creates the database,
 * migrates it and creates the first account, and does nothing the next time.
 */
import { bucket, defineRailway, image, project, service, volume } from "railway/iac";

/* Letters and digits only, so the values need no escaping inside a URL. */
const PASSWORD = '${{secret(32, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")}}';

/*
 * 32 bytes in base64: 42 characters of any kind, one whose last two bits are
 * zero, as 32 bytes leave them, and one of padding.
 */
const APP_KEY =
  'base64:${{secret(42, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+/")}}' +
  '${{secret(1, "AEIMQUYcgkosw048")}}=';

export default defineRailway(() => {
  const postgresData = volume("postgres-data");

  const postgres = service("Postgres", {
    source: image("pgvector/pgvector:pg18"),
    env: {
      POSTGRES_PASSWORD: { generator: PASSWORD, description: "Password of the PostgreSQL administrator" },
    },
    volumeMounts: { "/var/lib/postgresql": postgresData },
  });

  const valkey = service("Valkey", {
    source: image("valkey/valkey:8"),
    start: '/bin/sh -c "exec valkey-server --requirepass $VALKEY_PASSWORD"',
    env: {
      VALKEY_PASSWORD: { generator: PASSWORD, description: "Password of Valkey" },
    },
  });

  const dimmi = service("dimmi", {
    source: image("ghcr.io/dimmihq/dimmi:latest"),
    preDeploy: "/dimmi install",
    healthcheck: "/up",
    healthcheckTimeout: 120,
    env: {
      DIMMI_INSTALL__OWNER__EMAIL: {
        value: "",
        description: "Your email address. You sign in with it as the owner of the first workspace",
      },
      DIMMI_INSTALL__OWNER__PASSWORD: {
        generator: PASSWORD,
        description: "Your first password. Change it once you have signed in",
      },
      PORT: "8080",
      DIMMI_APP__ENV: "production",
      DIMMI_APP__URL: "https://${{RAILWAY_PUBLIC_DOMAIN}}",
      DIMMI_APP__KEY: {
        generator: APP_KEY,
        description: "Encrypts secrets in the database. Keep a copy and never change it",
      },
      /* Railway's edge reaches services from this range. */
      DIMMI_HTTP__TRUSTED_PROXIES: "100.64.0.0/10",
      DIMMI_MIGRATIONS__AUTO: "false",
      /* The app's own role, which row-level security holds back. Never use the administrator here. */
      DATABASE_APP_PASSWORD: { generator: PASSWORD, description: "Password of the app's own database role" },
      DIMMI_DATABASE__URL:
        "postgres://dimmi_app:${{DATABASE_APP_PASSWORD}}@${{Postgres.RAILWAY_PRIVATE_DOMAIN}}:5432/dimmi?sslmode=disable",
      DIMMI_INSTALL__DATABASE_ADMIN_URL:
        "postgres://postgres:${{Postgres.POSTGRES_PASSWORD}}@${{Postgres.RAILWAY_PRIVATE_DOMAIN}}:5432/postgres?sslmode=disable",
      DIMMI_REDIS__URL: "redis://:${{Valkey.VALKEY_PASSWORD}}@${{Valkey.RAILWAY_PRIVATE_DOMAIN}}:6379",
      DIMMI_ENCRYPTION__KEK: "local",
      DIMMI_FILESYSTEMS__DEFAULT: "s3",
      DIMMI_FILESYSTEMS__DISKS__S3__DRIVER: "s3",
      DIMMI_FILESYSTEMS__DISKS__S3__LINKS: "app",
      DIMMI_FILESYSTEMS__DISKS__S3__BUCKET: "${{files.BUCKET}}",
      DIMMI_FILESYSTEMS__DISKS__S3__ENDPOINT: "${{files.ENDPOINT}}",
      DIMMI_FILESYSTEMS__DISKS__S3__REGION: "${{files.REGION}}",
      DIMMI_FILESYSTEMS__DISKS__S3__ACCESS_KEY_ID: "${{files.ACCESS_KEY_ID}}",
      DIMMI_FILESYSTEMS__DISKS__S3__SECRET_ACCESS_KEY: "${{files.SECRET_ACCESS_KEY}}",
    },
  });

  return project("dimmi", { resources: [postgresData, postgres, valkey, bucket("files"), dimmi] });
});
