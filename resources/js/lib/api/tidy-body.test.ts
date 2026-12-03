import { describe, expect, it } from "vitest";

import { tidyBody } from "./inbox";

describe("tidyBody", () => {
  it("drops the empty paragraphs the composer leaves at the end", () => {
    expect(tidyBody("thank you for contacting us.\n\n\n\n&nbsp;\n")).toBe("thank you for contacting us.");
    expect(tidyBody("hi\n\n&nbsp;\n\n&nbsp;")).toBe("hi");
  });

  it("keeps blank lines inside the message", () => {
    expect(tidyBody("first\n\n&nbsp;\n\nsecond")).toBe("first\n\n&nbsp;\n\nsecond");
  });
});
