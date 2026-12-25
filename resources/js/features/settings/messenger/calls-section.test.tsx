import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type { WidgetSettings } from "@/lib/api/widget-settings";

import { CallsSection } from "./calls-section";

function settings(change: Partial<WidgetSettings>): WidgetSettings {
  return {
    calls_available: true,
    calls_enabled: false,
    calls_confirmed: false,
    calls_voice: "warm",
    ...change,
  } as WidgetSettings;
}

const toggle = () => screen.getByRole<HTMLInputElement>("switch", { name: "Voice calls" });

describe("messenger calls", () => {
  it("turns on only after the site is confirmed", () => {
    const set = vi.fn();
    const { rerender } = render(<CallsSection value={settings({})} set={set} locked={false} />);
    expect(toggle().disabled).toBe(true);
    fireEvent.click(screen.getByRole("checkbox"));
    expect(set).toHaveBeenCalledWith({ calls_confirmed: true });

    rerender(<CallsSection value={settings({ calls_confirmed: true })} set={set} locked={false} />);
    fireEvent.click(toggle());
    expect(set).toHaveBeenCalledWith({ calls_enabled: true });
  });

  it("says what an install without a voice is missing", () => {
    render(<CallsSection value={settings({ calls_available: false })} set={vi.fn()} locked={false} />);

    expect(toggle().disabled).toBe(true);
    expect(screen.getByText(/Gemini or OpenAI key/)).toBeTruthy();
  });
});
