import { forgetOrigin, rememberOrigin, takeOrigin } from "./origin";

function from(referrer: string): Document {
  const doc = document.implementation.createHTMLDocument();
  Object.defineProperty(doc, "referrer", { value: referrer });

  return doc;
}

function at(address: string): Location {
  return new URL(address) as unknown as Location;
}

const signup = "https://dimmi.example.com/signup";

afterEach(() => window.sessionStorage.clear());

describe("origin", () => {
  it("keeps the other site's host, never its full address, and gives it once", () => {
    rememberOrigin(from("https://www.example.org/search?q=private"), at(signup));

    expect(takeOrigin()).toEqual({ source: "example.org", landing: "/signup" });
    expect(takeOrigin()).toBeNull();
  });

  it("prefers the link's campaign tags", () => {
    rememberOrigin(from("https://example.org/"), at(`${signup}?utm_source=newsletter&utm_campaign=launch`));

    expect(takeOrigin()).toEqual({ source: "newsletter", campaign: "launch", landing: "/signup" });
  });

  it("uses the tags the website kept", () => {
    window.sessionStorage.setItem("dimmi_utm", JSON.stringify({ utm_source: "x", utm_campaign: "fall" }));
    rememberOrigin(from(""), at(signup));

    expect(takeOrigin()).toEqual({ source: "x", campaign: "fall", landing: "/signup" });
  });

  it("names no source for a visit from the same site or from nowhere", () => {
    rememberOrigin(from("https://dimmi.example.com/pricing"), at(signup));
    expect(takeOrigin()).toEqual({ landing: "/signup" });

    rememberOrigin(from(""), at(signup));
    expect(takeOrigin()).toEqual({ landing: "/signup" });
  });

  it("keeps the first origin when the page opens again", () => {
    rememberOrigin(from("https://example.org/"), at(signup));
    rememberOrigin(from("https://accounts.example.net/"), at(signup));

    expect(takeOrigin()?.source).toBe("example.org");
  });

  it("forgets", () => {
    rememberOrigin(from("https://example.org/"), at(signup));
    forgetOrigin();

    expect(takeOrigin()).toBeNull();
  });
});
