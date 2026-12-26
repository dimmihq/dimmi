import { fireEvent, render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";

import type { WidgetSettings } from "@/lib/api/widget-settings";

import { CallsSection } from "./calls-section";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, params }: { children: ReactNode; params: { section: string } }) => (
    <a href={`/d/settings/${params.section}`}>{children}</a>
  ),
}));

function settings(change: Partial<WidgetSettings>): WidgetSettings {
  return {
    calls_available: true,
    calls_need_card: false,
    calls_enabled: false,
    calls_voice: "warm",
    ...change,
  } as WidgetSettings;
}

const toggle = () => screen.getByRole<HTMLInputElement>("switch", { name: "Voice calls" });

describe("messenger calls", () => {
  it("turns on with one click", () => {
    const set = vi.fn();
    render(<CallsSection value={settings({})} set={set} locked={false} cloud />);

    fireEvent.click(toggle());
    expect(set).toHaveBeenCalledWith({ calls_enabled: true });
    expect(screen.queryByRole("checkbox")).toBeNull();
  });

  it("says that dimmi turned calls off for a workspace on the cloud", () => {
    render(<CallsSection value={settings({ calls_available: false })} set={vi.fn()} locked={false} cloud />);

    expect(toggle().disabled).toBe(true);
    expect(screen.getByText(/turned off for this workspace/)).toBeTruthy();
  });

  it("asks for a card and links to where one is added", () => {
    render(
      <CallsSection
        value={settings({ calls_available: false, calls_need_card: true, calls_enabled: true })}
        set={vi.fn()}
        locked={false}
        cloud
      />,
    );

    expect(toggle().disabled).toBe(true);
    expect(toggle().checked).toBe(false);
    expect(screen.getByRole<HTMLAnchorElement>("link", { name: "Add a card" }).href).toContain("/d/settings/billing");
  });

  it("says what an install without a voice is missing", () => {
    render(<CallsSection value={settings({ calls_available: false })} set={vi.fn()} locked={false} cloud={false} />);

    expect(toggle().disabled).toBe(true);
    expect(screen.getByText(/Google or OpenAI key/)).toBeTruthy();
  });
});
