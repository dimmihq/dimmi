import { act, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { ComposerField } from "./composer-field";
import type { RichEditorProps } from "./rich-editor";

const arrival = vi.hoisted(() => ({ now: vi.fn<(module: unknown) => void>() }));

vi.mock("./load-editor", () => ({
  loadedEditor: () => undefined,
  loadEditor: () =>
    new Promise((resolve) => {
      arrival.now.mockImplementation(resolve);
    }),
}));

const field = ({ autoFocus }: RichEditorProps) => <p>{autoFocus === false ? "leaves the focus" : "takes the focus"}</p>;

it("takes the focus once it is asked for again, after the editor arrived in a field nobody was in", async () => {
  const composer = (focusKey: string) => (
    <ComposerField
      value=""
      label="Internal note"
      placeholder=""
      focusKey={focusKey}
      onChange={vi.fn()}
      onSubmit={vi.fn()}
      onBlur={vi.fn()}
      onFiles={vi.fn()}
    />
  );
  const { rerender } = render(composer("note-0"));
  act(() => screen.getByRole("textbox").blur());

  await act(async () => arrival.now({ default: field }));
  expect(screen.getByText("leaves the focus")).toBeTruthy();

  rerender(composer("note-1"));
  expect(screen.getByText("takes the focus")).toBeTruthy();
});
