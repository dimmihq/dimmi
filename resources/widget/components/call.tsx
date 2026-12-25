/*
 * A call in progress, docked at the foot of the panel: a light that moves
 * with the voices, who is on the line and for how long, and the buttons to
 * mute and hang up. Its words fill the thread above as they are spoken. On
 * a conversation it takes the composer's place until the call is over.
 */
import type { LineUpdate } from "../lib/call/line";
import { type CallTexts, clock, problem } from "../lib/call_words";
import { CloseIcon, HangUpIcon, MicIcon, MicOffIcon } from "./icons";

export interface CallView extends LineUpdate {
  muted: boolean;
  /* seconds is how long the call has run, nothing before it connected. */
  seconds?: number;
}

function status(call: CallView, texts: CallTexts): string {
  const words = {
    connecting: texts.call_connecting,
    agent: texts.call_listening,
    ringing: texts.call_ringing,
    teammate: texts.call_on_line,
    ended: "",
  };

  return words[call.state];
}

function Ended({ call, texts }: { call: CallView; texts: CallTexts }) {
  const wrong = problem(call.reason, texts);

  return (
    <div className="call" data-state="ended" role="status">
      <span className="text">
        <strong>{texts.call_ended}</strong>
        <small>{wrong ?? clock(call.seconds ?? 0)}</small>
      </span>
      <button className="icon-button" type="button" data-line="dismiss" aria-label="Close">
        <CloseIcon />
      </button>
    </div>
  );
}

export function Call({ call, texts }: { call: CallView; texts: CallTexts }) {
  if (call.state === "ended") {
    return <Ended call={call} texts={texts} />;
  }

  const teammate = call.state === "teammate";

  return (
    <div className="call" data-state={call.state}>
      <span className="orb" aria-hidden="true">
        <i />
      </span>
      <span className="text" role="status">
        <strong>{teammate ? call.teammate : texts.ai_agent}</strong>
        <small>
          {status(call, texts)}
          <time>{call.seconds === undefined ? "" : clock(call.seconds)}</time>
        </small>
      </span>
      <button
        className="icon-button"
        type="button"
        data-line="mute"
        aria-pressed={String(call.muted)}
        aria-label={call.muted ? texts.call_unmute : texts.call_mute}
      >
        {call.muted ? <MicOffIcon /> : <MicIcon />}
      </button>
      <button className="hang-up" type="button" data-line="end" aria-label={texts.call_end}>
        <HangUpIcon />
      </button>
      <p className="call-note">{teammate ? texts.call_notice : texts.call_notice_ai}</p>
    </div>
  );
}
