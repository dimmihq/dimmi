import { appSections, pageAt, settingsSections } from "./navigation";
import { canSee, visibleSections } from "./page-access";

/* The permissions a plain member holds, from app/auth/roles.go. */
const member = [
  "conversations:read",
  "conversations:write",
  "contacts:read",
  "contacts:write",
  "articles:read",
  "articles:write",
  "members:read",
  "notifications:read",
  "notifications:write",
  "widgets:read",
  "identity:read",
  "email:read",
  "email_signatures:manage_own",
  "help_centers:read_settings",
  "ai:read",
  "ai:write",
  "ai_actions:read",
  "changelog:read",
  "changelog:write",
  "feedback:read",
  "feedback:write",
  "workflows:read",
  "broadcasts:read",
  "broadcasts:write",
  "series:read",
  "series:write",
  "tickets:read",
  "tickets:write",
];

const labels = (permissions: string[] | undefined) =>
  visibleSections(settingsSections({ billing: true }), permissions).flatMap((section) =>
    section.items.map((item) => item.label),
  );

describe("visibleSections", () => {
  it("shows a member their own account and nothing that configures the workspace", () => {
    const shown = labels(member);

    for (const label of ["Profile", "Preferences", "Notifications", "Security & access", "Saved replies", "Email"]) {
      expect(shown).toContain(label);
    }
    for (const label of ["Usage", "Billing", "Workspace", "Members", "Roles", "Audit log", "Webhooks", "Inboxes"]) {
      expect(shown).not.toContain(label);
    }
  });

  it("drops a section left with no page", () => {
    const keys = visibleSections(settingsSections({ billing: true }), member).map((section) => section.key);

    expect(keys).not.toContain("administration");
    expect(keys).not.toContain("developers");
  });

  it("hides every gated page until the permissions are known", () => {
    expect(labels(undefined)).not.toContain("Inboxes");
    expect(labels(undefined)).toContain("Profile");
  });

  it("shows billing to whoever may read it", () => {
    expect(labels([...member, "billing:read"])).toEqual(expect.arrayContaining(["Usage", "Billing"]));
  });

  it("lists every workspace page for a member", () => {
    const shown = visibleSections(appSections(), member).flatMap((section) => section.items.map((item) => item.key));

    expect(shown).toEqual(expect.arrayContaining(["inbox", "reports", "customers", "broadcasts", "agents"]));
  });
});

describe("canSee", () => {
  it("guards a page's own pages, such as an invoice under billing", () => {
    const key = pageAt("/d/settings/billing/invoices/bivc_1");

    expect(key).toBe("settings-billing");
    expect(canSee(key, member)).toBe(false);
    expect(canSee(key, ["billing:read"])).toBe(true);
  });

  it("lets everyone see their own account pages", () => {
    expect(canSee(pageAt("/d/settings/profile"), [])).toBe(true);
  });
});
