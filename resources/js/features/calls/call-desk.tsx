/*
 * The card a voice call shows in, over whatever page the teammate is on:
 * how many callers wait in the queue, then who is calling, with buttons to pick up or leave it, then the call
 * itself, with a clock, a light that moves with the visitor's voice, and
 * buttons to mute and hang up.
 */
import { RiCloseLine, RiMicLine, RiMicOffLine, RiPhoneFill } from "@remixicon/react";
import { type ReactNode, useEffect, useRef, useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { IconButton } from "@/components/base/buttons/icon-button";

import type { WaitingCall } from "@/lib/api/calls";

import { type CurrentCall, useCallDesk } from "./use-call-desk";

/*
 * unnamed stands in for a visitor who never said who they are.
 */
const unnamed = "A visitor";

function Card({ label, children }: { label: string; children: ReactNode }) {
  return (
    <section
      aria-label={label}
      className="fixed end-4 bottom-4 z-50 flex w-80 max-w-[calc(100vw-2rem)] flex-col gap-3 rounded-2xl border border-border-button-default bg-background-primary-default p-4 shadow-lg"
    >
      {children}
    </section>
  );
}

/*
 * Light swells with the visitor's voice.
 */
function Light({ level }: { level: () => number }) {
  const dot = useRef<HTMLSpanElement>(null);
  const read = useRef(level);
  read.current = level;
  useEffect(() => {
    let frame = 0;
    const paint = () => {
      if (dot.current) {
        dot.current.style.scale = String(0.7 + read.current() * 0.6);
      }
      frame = requestAnimationFrame(paint);
    };
    paint();
    return () => cancelAnimationFrame(frame);
  }, []);

  return (
    <span aria-hidden className="grid size-9 shrink-0 place-items-center rounded-full bg-green-500/15">
      <span ref={dot} className="size-5 rounded-full bg-green-500" />
    </span>
  );
}

/*
 * callers counts who waits, in words.
 */
function callers(count: number): string {
  return count === 1 ? "1 caller waiting" : `${count} callers waiting`;
}

/*
 * Waiting is one caller in the queue, how long they have waited, and the
 * button to take them before their turn.
 */
function Waiting({ call, onPick }: { call: WaitingCall; onPick: () => void }) {
  const clock = useClock(Date.parse(call.queued_at));

  return (
    <li className="flex items-center gap-3">
      <div className="min-w-0 flex-1">
        <p className="truncate text-body-medium text-text-primary">{call.visitor || unnamed}</p>
        <p className="text-body-2-regular text-text-secondary tabular-nums">Waiting {clock}</p>
      </div>
      <Button size="small" variant="secondary" onClick={onPick}>
        Pick up
      </Button>
    </li>
  );
}

/*
 * Queue is a small count of who waits, which opens to the callers
 * themselves. It stays small so it covers nothing for those who don't take
 * calls.
 */
function Queue({ waiting, onPick }: { waiting: WaitingCall[]; onPick: (call: WaitingCall) => void }) {
  const [open, setOpen] = useState(false);
  if (!open) {
    return (
      <div className="fixed end-4 bottom-4 z-50 rounded-xl bg-background-primary-default shadow-lg">
        <Button size="small" variant="secondary" aria-expanded={false} onClick={() => setOpen(true)}>
          {callers(waiting.length)}
        </Button>
      </div>
    );
  }

  return (
    <Card label="Callers waiting">
      <div className="flex items-center justify-between gap-3">
        <p className="text-body-medium text-text-primary">{callers(waiting.length)}</p>
        <IconButton size="small" icon={RiCloseLine} aria-label="Close" onClick={() => setOpen(false)} />
      </div>
      <ul className="flex max-h-72 flex-col gap-3 overflow-y-auto">
        {waiting.map((call) => (
          <Waiting key={call.id} call={call} onPick={() => onPick(call)} />
        ))}
      </ul>
    </Card>
  );
}

/*
 * useClock is how long the call has run, as a phone shows it.
 */
function useClock(since: number | null): string | null {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);
  if (since === null) {
    return null;
  }
  const seconds = Math.max(0, Math.floor((now - since) / 1000));

  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

function OnCall({
  current,
  waiting,
  level,
  onMute,
  onHangUp,
}: {
  current: CurrentCall;
  waiting: number;
  level: () => number;
  onMute: () => void;
  onHangUp: () => void;
}) {
  const clock = useClock(current.since);

  return (
    <Card label="Call">
      <div className="flex items-center gap-3">
        <Light level={level} />
        <div className="min-w-0 flex-1">
          <p className="truncate text-body-medium text-text-primary">{current.call.visitor.name || unnamed}</p>
          <p className="text-body-2-regular text-text-secondary tabular-nums">{clock ?? "Connecting…"}</p>
        </div>
        <IconButton
          size="small"
          icon={current.muted ? RiMicOffLine : RiMicLine}
          aria-label={current.muted ? "Unmute" : "Mute"}
          aria-pressed={current.muted}
          onClick={onMute}
        />
        <Button size="small" variant="danger" onClick={onHangUp}>
          Hang up
        </Button>
      </div>
      {waiting > 0 ? <p className="text-body-2-regular text-text-secondary">{callers(waiting)}</p> : null}
    </Card>
  );
}

export function CallDesk({ workspace }: { workspace: string }) {
  const desk = useCallDesk(workspace);
  const { ringing, waiting, current } = desk;
  if (current) {
    return (
      <OnCall current={current} waiting={waiting.length} level={desk.level} onMute={desk.mute} onHangUp={desk.hangUp} />
    );
  }
  if (!ringing) {
    return waiting.length > 0 ? <Queue waiting={waiting} onPick={desk.pick} /> : null;
  }

  return (
    <Card label="Incoming call">
      <div role="alert" className="flex items-center gap-3">
        <span
          aria-hidden
          className="grid size-9 shrink-0 animate-pulse place-items-center rounded-full bg-green-500 text-white"
        >
          <RiPhoneFill className="size-5" />
        </span>
        <div className="min-w-0 flex-1">
          <p className="truncate text-body-medium text-text-primary">{ringing.visitor.name || unnamed}</p>
          <p className="text-body-2-regular text-text-secondary">On the line with your AI agent, asking for a person</p>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-2">
        <Button size="small" variant="secondary" onClick={() => desk.decline(ringing)}>
          Decline
        </Button>
        <Button size="small" onClick={() => desk.answer(ringing)}>
          Pick up
        </Button>
      </div>
    </Card>
  );
}
