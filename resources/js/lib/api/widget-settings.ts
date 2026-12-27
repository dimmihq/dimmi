/*
 * The workspace's messengers, as far as installing one and placing it
 * needs: its id, which the snippet on a site names, its name and the
 * inbox its conversations land in. A new messenger and a move to
 * another inbox go through here too.
 */
import { queryOptions } from "@tanstack/react-query";

import type { AudienceRules } from "./audiences";
import { request } from "./client";

export interface WidgetSummary {
  id: string;
  name: string;
  /* The channel connection the messenger's conversations come in on. */
  channel_connection_id: string;
  enabled: boolean;
  inbox: { id: string; name: string };
  last_boot_at: string | null;
}

export function widgetSettingsQuery(workspace: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "widget-settings"],
    queryFn: () => request<WidgetSummary[]>("GET", "/widget-settings", undefined, { workspace }),
  });
}

/*
 * createWidget adds a messenger whose conversations land in the inbox.
 */
export function createWidget(workspace: string, name: string, inbox: string): Promise<WidgetSummary> {
  return request<WidgetSummary>("POST", "/widget-settings", { name, inbox_id: inbox }, { workspace });
}

/*
 * moveWidget sends the messenger's new conversations to another inbox.
 */
export function moveWidget(workspace: string, widget: string, inbox: string): Promise<WidgetSummary> {
  return request<WidgetSummary>(
    "PATCH",
    `/widget-settings/${encodeURIComponent(widget)}`,
    { inbox_id: inbox },
    { workspace },
  );
}

/*
 * installSnippet is the script tag that loads the messenger on a site.
 */
export function installSnippet(origin: string, widget: string): string {
  return `<script async src="${origin}/widget/v1/loader.js" data-app-id="${widget}"></script>`;
}

/*
 * MessengerSound is one of the built-in sounds a messenger plays when the
 * customer sends a message or a reply arrives.
 */
export type MessengerSound = "none" | "pop" | "chime" | "bubble" | "swoosh" | "tick";

/*
 * WidgetAppearance is a messenger's look as its settings store it.
 */
export interface WidgetAppearance {
  primary_color: string;
  header_color: string | null;
  button_color: string | null;
  background: {
    type: "solid" | "gradient" | "image";
    gradient?: { from: string; to: string; angle: number };
    fade: boolean;
  };
  theme: "auto" | "light" | "dark";
  position: "right" | "left";
  padding_x: number;
  padding_y: number;
  font: "system" | "inherit";
  sound: boolean;
  sent_sound: MessengerSound;
  reply_sound: MessengerSound;
  launcher: { style: "bubble" | "tab" | "hidden"; shape: "circle" | "squircle"; label: string; icon: string };
}

/*
 * HomeLink is one link a messenger lists on its home screen.
 */
export interface HomeLink {
  title: string;
  url: string;
  icon: "link" | "calendar" | "book" | "mail" | "phone" | "chat" | "video" | "help";
}

/*
 * WidgetSettings is one messenger as its settings page edits it. Texts
 * holds only the words someone changed from the defaults.
 */
/*
 * MessengerAudiences are who sees a messenger's launcher, who may start a
 * conversation, and who sees each tab. A missing rule means everyone.
 */
export interface MessengerAudiences {
  launcher?: AudienceRules | null;
  start?: AudienceRules | null;
  tabs?: { help?: AudienceRules | null; changelog?: AudienceRules | null };
}

/*
 * saveMessengerAudiences changes a messenger's rules: a rule sent
 * replaces that one, null removes it, one left out stays.
 */
export function saveMessengerAudiences(
  workspace: string,
  widget: string,
  rules: MessengerAudiences,
): Promise<{ rules: MessengerAudiences }> {
  return request<{ rules: MessengerAudiences }>(
    "PATCH",
    `/widget-settings/${encodeURIComponent(widget)}/audiences`,
    rules,
    { workspace },
  );
}

export interface WidgetSettings extends WidgetSummary {
  audiences: MessengerAudiences;
  appearance: WidgetAppearance;
  texts: Record<string, string>;
  /** The messenger's own words for one language, by language tag, ahead of the shared texts. */
  texts_by_locale: Record<string, Record<string, string>>;
  locale: string;
  reply_time: "auto" | "minutes" | "hours" | "day";
  show_team_avatars: boolean;
  show_availability: boolean;
  allowed_origins: string[];
  allow_anonymous: boolean;
  collect_email: "never" | "offline" | "always";
  require_email_when_offline: boolean;
  attachments_enabled: boolean;
  max_attachment_mb: number;
  native_apps_enabled: boolean;
  help_tab_enabled: boolean;
  changelog_tab_enabled: boolean;
  /* calls_available says the workspace may turn calls on. */
  calls_available: boolean;
  /* calls_need_card says a card on file is all that is missing. */
  calls_need_card: boolean;
  calls_enabled: boolean;
  calls_voice: "warm" | "bright" | "calm" | "deep";
  intercom_shim: boolean;
  show_branding: boolean | null;
  home_links: HomeLink[];
  last_boot_at: string | null;
  last_boot_origin: string | null;
}

/*
 * WidgetChange is what a save sends: any of the settings, the look and
 * the words merged over what the messenger has.
 */
export type WidgetChange = Partial<
  Omit<
    WidgetSettings,
    "id" | "inbox" | "appearance" | "calls_available" | "calls_need_card" | "last_boot_at" | "last_boot_origin"
  >
> & {
  appearance?: Partial<Omit<WidgetAppearance, "launcher" | "background">> & {
    launcher?: Partial<WidgetAppearance["launcher"]>;
    background?: Partial<WidgetAppearance["background"]>;
  };
};

export function widgetQuery(workspace: string, widget: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "widget-settings", widget],
    queryFn: () =>
      request<WidgetSettings>("GET", `/widget-settings/${encodeURIComponent(widget)}`, undefined, { workspace }),
  });
}

/*
 * updateWidget saves a change to the messenger.
 */
export function updateWidget(workspace: string, widget: string, change: WidgetChange): Promise<WidgetSettings> {
  return request<WidgetSettings>("PATCH", `/widget-settings/${encodeURIComponent(widget)}`, change, { workspace });
}

/*
 * previewWidget returns the config the messenger would serve with the
 * change saved, without saving it, in the language given or the one the
 * browser asks for.
 */
export function previewWidget(
  workspace: string,
  widget: string,
  change: WidgetChange,
  signal?: AbortSignal,
  locale?: string,
): Promise<Record<string, unknown>> {
  const query = locale ? `?locale=${encodeURIComponent(locale)}` : "";
  return request<Record<string, unknown>>(
    "POST",
    `/widget-settings/${encodeURIComponent(widget)}/preview${query}`,
    change,
    {
      workspace,
      signal,
    },
  );
}

/*
 * deleteWidget removes the messenger; sites using its snippet stop
 * showing it.
 */
export function deleteWidget(workspace: string, widget: string): Promise<void> {
  return request<void>("DELETE", `/widget-settings/${encodeURIComponent(widget)}`, undefined, { workspace });
}
