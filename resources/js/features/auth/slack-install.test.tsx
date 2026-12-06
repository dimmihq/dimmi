import { fireEvent, screen, waitFor } from "@testing-library/react";

import type { Me } from "@/lib/api/auth";

import { SlackInstallPage } from "./slack-install";
import { answer, config, renderWithQueries } from "./test-utils";

afterEach(() => {
  vi.unstubAllGlobals();
});

const pending = {
  object: "pending_integration",
  provider: "slack",
  account_name: "Acme",
  name: "Ada Lovelace",
  email: "ada@example.com",
  taken: false,
  expires_at: "2026-12-06T01:00:00Z",
};

const me = { object: "me", user: { email: "ada@example.com" }, workspaces: [] } as unknown as Me;

function workspace(id: string, name: string) {
  return { id, object: "workspace", name, slug: name.toLowerCase() };
}

describe("SlackInstallPage", () => {
  it("says why the install stopped at Slack", () => {
    renderWithQueries(<SlackInstallPage config={config} me={null} error="denied" />);

    expect(screen.getByText("Install cancelled")).toBeTruthy();
  });

  it("signs a stranger up with what Slack told", async () => {
    answer([200, { data: pending }]);
    renderWithQueries(<SlackInstallPage config={config} me={null} />);

    const name = (await screen.findByLabelText(/full name/i)) as HTMLInputElement;
    expect(name.value).toBe("Ada Lovelace");
    expect((screen.getByLabelText(/^email/i) as HTMLInputElement).value).toBe("ada@example.com");
    expect((screen.getByLabelText(/workspace name/i) as HTMLInputElement).value).toBe("Acme");
  });

  it("refuses a slack workspace another dimmi workspace holds", async () => {
    answer([200, { data: { ...pending, taken: true } }]);
    renderWithQueries(<SlackInstallPage config={config} me={null} />);

    expect(await screen.findByText("Already connected")).toBeTruthy();
  });

  it("says when the install expired", async () => {
    answer([404, { code: "integration_pending_missing", message: "expired" }]);
    renderWithQueries(<SlackInstallPage config={config} me={null} />);

    expect(await screen.findByText("This install expired")).toBeTruthy();
  });

  it("lets someone with several workspaces pick one", async () => {
    const fetch = answer(
      [200, { data: pending }],
      [200, { data: [workspace("ws_1", "One"), workspace("ws_2", "Two")] }],
      [403, { code: "email_unverified", message: "Verify" }],
    );
    renderWithQueries(<SlackInstallPage config={config} me={me} />);

    fireEvent.click(await screen.findByText("Two"));
    fireEvent.click(screen.getByRole("button", { name: "Connect Slack" }));

    expect(await screen.findByText("Verify your email first")).toBeTruthy();
    const [path, init] = fetch.mock.calls[2] ?? [];
    expect(path).toBe("/api/v1/integrations/slack/pending/attachments");
    expect((init as RequestInit).headers).toMatchObject({ "Dimmi-Workspace": "ws_2" });
  });

  it("attaches at once to the only workspace", async () => {
    const fetch = answer(
      [200, { data: pending }],
      [200, { data: [workspace("ws_1", "One")] }],
      [409, { code: "integration_account_taken", message: "taken" }],
    );
    renderWithQueries(<SlackInstallPage config={config} me={me} />);

    await waitFor(() => expect(fetch).toHaveBeenCalledTimes(3));
    expect(await screen.findByText("Already connected")).toBeTruthy();
  });
});
