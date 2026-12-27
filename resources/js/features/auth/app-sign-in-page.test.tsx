import { fireEvent, screen, waitFor } from "@testing-library/react";

import { AppSignInPage } from "./app-sign-in-page";
import { answer, renderWithQueries } from "./test-utils";

afterEach(() => {
  vi.unstubAllGlobals();
});

const user = { name: "Ada", email: "ada@example.com" };

describe("AppSignInPage", () => {
  it("opens the app only once the person agrees", async () => {
    const fetch = answer([201, { data: { redirect_to: "dimmi://sign-in?code=abc&state=xyz" } }]);
    const open = vi.fn();
    renderWithQueries(<AppSignInPage challenge="challenge" state="xyz" user={user} open={open} />);

    expect(screen.getByText("ada@example.com")).toBeTruthy();
    expect(fetch).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Continue as Ada" }));

    await waitFor(() => expect(open).toHaveBeenCalledWith("dimmi://sign-in?code=abc&state=xyz"));
    expect(JSON.parse(fetch.mock.calls[0]?.[1].body)).toEqual({ challenge: "challenge", state: "xyz" });
  });

  it("says why when the sign-in cannot be handed over", async () => {
    answer([422, { code: "invalid", message: "The challenge is wrong." }]);
    renderWithQueries(<AppSignInPage challenge="" state="xyz" user={user} open={vi.fn()} />);

    fireEvent.click(screen.getByRole("button", { name: "Continue as Ada" }));

    expect((await screen.findByRole("alert")).textContent).toBe("The challenge is wrong.");
  });
});
