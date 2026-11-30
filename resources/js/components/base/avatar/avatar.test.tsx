import { fireEvent, render, waitFor } from "@testing-library/react";

import { Avatar, gravatarUrl } from "./avatar";

describe("Avatar", () => {
  it("shows the initials when its photo fails to load", () => {
    const { container } = render(<Avatar src="https://example.test/gone.jpg" initials="H" />);
    const photo = container.querySelector("img");
    expect(photo).not.toBeNull();

    fireEvent.error(photo as HTMLImageElement);

    expect(container.querySelector("img")).toBeNull();
    expect(container.textContent).toBe("H");
  });

  it("tries again when given another photo", () => {
    const { container, rerender } = render(<Avatar src="https://example.test/gone.jpg" initials="H" />);
    fireEvent.error(container.querySelector("img") as HTMLImageElement);

    rerender(<Avatar src="https://example.test/new.jpg" initials="H" />);

    expect(container.querySelector("img")?.getAttribute("src")).toBe("https://example.test/new.jpg");
  });

  it("hashes the trimmed, lowercased email for its Gravatar", async () => {
    expect(await gravatarUrl("  MyEmailAddress@example.com ")).toBe(
      "https://gravatar.com/avatar/84059b07d4be67b806386c0aad8070a23f18836bbaae342275dc0a83414c32ee?d=404&s=72",
    );
  });

  it("shows the email's Gravatar without a photo, then the initials when Gravatar has none", async () => {
    const { container } = render(<Avatar email="kim@example.test" initials="K" />);

    await waitFor(() => expect(container.querySelector("img")?.getAttribute("src")).toMatch(/^https:\/\/gravatar\.com\/avatar\//));
    fireEvent.error(container.querySelector("img") as HTMLImageElement);

    expect(container.querySelector("img")).toBeNull();
    expect(container.textContent).toBe("K");
  });

  it("keeps its own photo over the Gravatar", () => {
    const { container } = render(<Avatar src="https://example.test/me.jpg" email="kim@example.test" initials="K" />);

    expect(container.querySelector("img")?.getAttribute("src")).toBe("https://example.test/me.jpg");
  });
});

