import { accessRequirement, reportAccessRequirement } from "./access-required";
import { ApiError, request } from "./client";

function respond(status: number, body?: unknown) {
  const text = body === undefined ? null : typeof body === "string" ? body : JSON.stringify(body);
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(text, { status })));
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("request", () => {
  it("sends JSON to the API with the session cookie and returns the data", async () => {
    respond(201, { data: { user: { name: "Ada" } } });

    const data = await request<{ user: { name: string } }>("POST", "/users", { name: "Ada" });

    expect(data.user.name).toBe("Ada");
    const [url, init] = vi.mocked(fetch).mock.calls[0] as [string, RequestInit];
    expect(url).toBe("/api/v1/users");
    expect(init.credentials).toBe("same-origin");
    expect(init.body).toBe('{"name":"Ada"}');
    expect((init.headers as Record<string, string>)["Content-Type"]).toBe("application/json");
  });

  it("sends a workspace that waits for a card to the billing page", async () => {
    respond(402, { code: "card_required", message: "Add a card to keep using the dashboard." });

    await expect(request("GET", "/tags")).rejects.toMatchObject({ status: 402, code: "card_required" });
    expect(accessRequirement()).toMatchObject({ requirement: "card_required", actionUrl: "/d/settings/billing" });
    reportAccessRequirement(null);
  });

  it("returns nothing for a response without a body", async () => {
    respond(204);

    await expect(request("DELETE", "/sessions/current")).resolves.toBeUndefined();
  });

  it("turns the error envelope into an ApiError with the first message of each field", async () => {
    respond(422, {
      code: "validation_failed",
      message: "The given data was invalid.",
      errors: { password: ["The password is too common.", "Another."] },
    });

    const error = await request("POST", "/users", {}).catch((e: unknown) => e);

    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({
      status: 422,
      code: "validation_failed",
      fields: { password: "The password is too common." },
    });
  });

  it("keeps errors that are a list in the details", async () => {
    const issues = [{ code: "missing_setting", step_id: "s_tag000001", message: "Pick 1 to 20 tags." }];
    respond(422, { code: "workflow_invalid", message: "The workflow cannot run as it is.", errors: issues });

    const error = await request("POST", "/workflows/wf_1/publications", {}).catch((e: unknown) => e);

    expect(error).toMatchObject({ code: "workflow_invalid", fields: {}, details: { errors: issues } });
  });

  it("still fails with an ApiError when the body is not the envelope", async () => {
    respond(502, "<html>Bad gateway</html>");

    const error = await request("GET", "/me").catch((e: unknown) => e);

    expect(error).toMatchObject({ status: 502, code: "unexpected_response" });
  });
});

describe("going too fast", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  function tooFast(retryAfter: string) {
    return new Response(JSON.stringify({ code: "too_many_requests", message: "Too many requests." }), {
      status: 429,
      headers: { "Retry-After": retryAfter },
    });
  }

  it("reads again once after a short wait", async () => {
    vi.useFakeTimers();
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValueOnce(tooFast("2"))
        .mockResolvedValueOnce(new Response(JSON.stringify({ data: { ok: true } }), { status: 200 })),
    );

    const read = request<{ ok: boolean }>("GET", "/me");
    await vi.advanceTimersByTimeAsync(2000);

    await expect(read).resolves.toEqual({ ok: true });
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it("never sends a write twice", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(tooFast("1")));

    await expect(request("POST", "/teams", { name: "Support" })).rejects.toMatchObject({
      status: 429,
      code: "too_many_requests",
    });
    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it("fails at once when the wait is long", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(tooFast("60")));

    await expect(request("GET", "/me")).rejects.toBeInstanceOf(ApiError);
    expect(fetch).toHaveBeenCalledTimes(1);
  });
});
