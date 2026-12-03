import { describe, expect, it, vi } from "vitest";

import { fromFacebook, runWhatsAppSignup, SignupCancelled } from "./whatsapp-signup";

describe("fromFacebook", () => {
  it("takes Meta's own origins", () => {
    expect(fromFacebook("https://www.facebook.com")).toBe(true);
    expect(fromFacebook("https://business.facebook.com")).toBe(true);
    expect(fromFacebook("https://facebook.com")).toBe(true);
  });

  it("turns away look-alike hosts and plain http", () => {
    expect(fromFacebook("https://evilfacebook.com")).toBe(false);
    expect(fromFacebook("https://facebook.com.evil.test")).toBe(false);
    expect(fromFacebook("http://www.facebook.com")).toBe(false);
    expect(fromFacebook("null")).toBe(false);
  });
});

/*
 * meta posts a session info message the way Meta's signup window does.
 */
function meta(data: Record<string, unknown>, event = "FINISH") {
  window.dispatchEvent(
    new MessageEvent("message", {
      origin: "https://www.facebook.com",
      data: JSON.stringify({ type: "WA_EMBEDDED_SIGNUP", event, data }),
    }),
  );
}

/*
 * fakeSDK stands in for Meta's SDK: login hands back the code at once.
 */
function fakeSDK(code: string | undefined) {
  window.FB = {
    init: () => undefined,
    login: (callback) => callback({ authResponse: code ? { code } : null }),
  };
}

const config = { app_id: "1", config_id: "2", graph_version: "v25.0" };

describe("runWhatsAppSignup", () => {
  it("waits for Meta's session info when the code comes first", async () => {
    fakeSDK("c0de");
    const signup = runWhatsAppSignup(config);
    await new Promise((r) => setTimeout(r, 20));
    meta({ phone_number_id: "PN1", messaging_account_ids: ["MA1"], business_id: "B1", is_on_biz_app: false });

    await expect(signup).resolves.toEqual({
      code: "c0de",
      waba_id: "MA1",
      phone_number_id: "PN1",
      business_id: "B1",
      coexistence: false,
    });
  });

  it("reads the account from version 4's waba_id", async () => {
    fakeSDK("c0de");
    const signup = runWhatsAppSignup(config);
    meta({ phone_number_id: "PN1", waba_id: "W1" });

    await expect(signup).resolves.toMatchObject({ waba_id: "W1", phone_number_id: "PN1" });
  });

  it("fails with what Meta sent when it never names the account and number", async () => {
    vi.useFakeTimers();
    fakeSDK("c0de");
    const signup = runWhatsAppSignup(config);
    meta({ current_step: "PHONE_NUMBER_SETUP" }, "CANCEL");
    const failed = expect(signup).rejects.toMatchObject({
      name: "SignupFailed",
      messages: [expect.objectContaining({ event: "CANCEL" })],
    });
    await vi.advanceTimersByTimeAsync(16_000);
    await failed;
    vi.useRealTimers();
  });

  it("counts a signup without a code as cancelled", async () => {
    fakeSDK(undefined);

    await expect(runWhatsAppSignup(config)).rejects.toBeInstanceOf(SignupCancelled);
  });
});
