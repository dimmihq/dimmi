import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { LineOptions } from "../../../widget/lib/call/line";
import { CallDesk } from "./call-desk";

const { api, navigate, toast, queue } = vi.hoisted(() => ({
  queue: { waiting: [] as unknown[], invalidate: vi.fn() },
  api: { answerCall: vi.fn(async () => ({})), declineCall: vi.fn(async () => undefined) },
  navigate: vi.fn(),
  toast: { error: vi.fn() },
}));
const listeners: Record<string, (envelope: unknown) => void> = {};
const announce = (event: string, data: unknown, channel = "member:mem_1") =>
  act(() => listeners[channel]?.({ event, data }));
let line: { options: LineOptions; mute: ReturnType<typeof vi.fn>; hangUp: ReturnType<typeof vi.fn> } | undefined;

vi.mock("@/lib/api/calls", () => ({ ...api, waitingCallsQuery: () => ({ queryKey: ["waiting"] }) }));
vi.mock("@/components/base/toast/toast", () => ({ toast }));
vi.mock("@/lib/api/workspace", () => ({ callerQuery: () => ({}) }));
vi.mock("@tanstack/react-query", () => ({
  useQuery: ({ queryKey }: { queryKey?: string[] }) => ({
    data: queryKey ? queue.waiting : { member: { id: "mem_1" } },
  }),
  useQueryClient: () => ({ invalidateQueries: queue.invalidate }),
}));
vi.mock("@tanstack/react-router", () => ({ useNavigate: () => navigate }));
vi.mock("@/lib/realtime/use-channel", () => ({
  useChannel: (channel: string, handlers: { onEnvelope: (envelope: unknown) => void }) => {
    listeners[channel] = handlers.onEnvelope;
  },
}));
vi.mock("../../../widget/lib/call/ringing", () => ({ ring: () => () => undefined }));
vi.mock("../../../widget/lib/call/line", () => ({
  Line: class {
    mute = vi.fn();
    hangUp = vi.fn();
    start = async () => undefined;
    level = () => ({ me: 0, them: 0 });
    constructor(readonly options: LineOptions) {
      line = this;
    }
  },
}));

const call = (id: string, name: string) => ({
  call_id: id,
  conversation_id: "conv_1",
  visitor: { name },
  expires_at: new Date(Date.now() + 30_000).toISOString(),
});

beforeEach(() => {
  vi.stubGlobal(
    "AudioContext",
    class {
      close = async () => undefined;
    },
  );
  line = undefined;
  queue.waiting = [];
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

describe("the call desk", () => {
  it("shows who is calling and stops when somebody else picks up", () => {
    render(<CallDesk workspace="wrk_1" />);
    expect(screen.queryByRole("region")).toBeNull();

    announce("call.ringing", call("vcl_1", "Ada"));
    expect(screen.getByRole("alert").textContent).toContain("Ada");

    announce("call.stopped", { call_id: "vcl_1" });
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("picks up, opens the conversation, mutes and hangs up", async () => {
    render(<CallDesk workspace="wrk_1" />);
    announce("call.ringing", call("vcl_1", "Ada"));
    fireEvent.click(screen.getByRole("button", { name: "Pick up" }));

    expect(navigate).toHaveBeenCalledWith({
      to: "/d/inbox/$view/$conversation",
      params: { view: "all", conversation: "conv_1" },
    });
    expect(line?.options.offers).toBe(false);
    await line?.options.ticket();
    expect(api.answerCall).toHaveBeenCalledWith("wrk_1", "vcl_1");

    expect(screen.getByText("Connecting…")).toBeTruthy();
    act(() => line?.options.update({ state: "teammate" }));
    expect(screen.getByText("0:00")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Mute" }));
    expect(line?.mute).toHaveBeenCalledWith(true);
    fireEvent.click(screen.getByRole("button", { name: "Hang up" }));
    expect(line?.hangUp).toHaveBeenCalled();
    act(() => line?.options.update({ state: "ended", reason: "teammate" }));
    expect(screen.queryByRole("region")).toBeNull();
    expect(toast.error).not.toHaveBeenCalled();
  });

  it("leaves a call to somebody else and shows the next one", () => {
    render(<CallDesk workspace="wrk_1" />);
    announce("call.ringing", call("vcl_1", "Ada"));
    announce("call.ringing", call("vcl_2", "Grace"));
    fireEvent.click(screen.getByRole("button", { name: "Decline" }));

    expect(api.declineCall).toHaveBeenCalledWith("wrk_1", "vcl_1");
    expect(screen.getByRole("alert").textContent).toContain("Grace");
  });

  it("lists who waits in the queue, and takes one before their turn", async () => {
    const waiting = (id: string, visitor: string | null) => ({
      id,
      visitor,
      conversation_id: "conv_2",
      ringing: false,
      queued_at: new Date(Date.now() - 65_000).toISOString(),
    });
    queue.waiting = [waiting("vcl_1", "Ada"), waiting("vcl_2", null)];
    render(<CallDesk workspace="wrk_1" />);
    announce("call.queue", {}, "workspace:wrk_1");
    expect(queue.invalidate).toHaveBeenCalledWith({ queryKey: ["waiting"] });

    fireEvent.click(screen.getByRole("button", { name: "2 callers waiting" }));
    expect(screen.getByRole("region").textContent).toContain("Waiting 1:05");
    const [, second] = screen.getAllByRole("button", { name: "Pick up" });
    fireEvent.click(second as HTMLElement);
    await line?.options.ticket();
    expect(api.answerCall).toHaveBeenCalledWith("wrk_1", "vcl_2");
    expect(screen.getByText("A visitor")).toBeTruthy();
    expect(screen.getByText("1 caller waiting")).toBeTruthy();
  });

  it("says when the call was already taken", () => {
    render(<CallDesk workspace="wrk_1" />);
    announce("call.ringing", call("vcl_1", "Ada"));
    fireEvent.click(screen.getByRole("button", { name: "Pick up" }));
    act(() => line?.options.update({ state: "ended", reason: "call_taken" }));

    expect(toast.error).toHaveBeenCalledWith("Someone else took the call, or the caller left");
  });
});
