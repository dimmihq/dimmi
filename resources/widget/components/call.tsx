/*
 * A call in progress, docked at the foot of the panel: a light that moves
 * with the voices, who is on the line and for how long, and the buttons to
 * mute and hang up. Its words fill the thread above as they are spoken. On
 * a conversation it takes the composer's place until the call is over.
 */
import type { LineUpdate } from "../lib/call/line";
import { type CallTexts, clock, expected, problem } from "../lib/call_words";
import { MusicIcon, MusicOffIcon } from "./call_icons";
import { CloseIcon, HangUpIcon, MicIcon, MicOffIcon } from "./icons";

export interface CallView extends LineUpdate {
  muted: boolean;
  /* seconds is how long the call has run, nothing before it connected. */
  seconds?: number;
  /* long is true once a visitor waited long enough to be offered the chat. */
  long?: boolean;
  /* quiet is true once a waiting visitor turned the music off. */
  quiet?: boolean;
}

function status(call: CallView, texts: CallTexts): string {
  const words = {
    connecting: texts.call_connecting,
    agent: texts.call_listening,
    waiting: expected(call.wait, texts),
    ringing: texts.call_ringing,
    teammate: texts.call_on_line,
    ended: "",
  };

  return words[call.state];
}

/*
 * who is on the line, or the visitor's place while nobody is.
 */
function who(call: CallView, texts: CallTexts): string {
  if (call.state === "teammate") {
    return call.teammate ?? "";
  }
  if (call.state !== "waiting" || !call.place) {
    return texts.ai_agent;
  }

  return call.place === 1 ? texts.call_next : texts.call_place.replace("{place}", String(call.place));
}

function note(call: CallView, texts: CallTexts): string {
  if (call.state === "waiting") {
    return texts.call_notice_wait;
  }

  return call.state === "teammate" ? texts.call_notice : texts.call_notice_ai;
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

function MuteButton({ call, texts }: { call: CallView; texts: CallTexts }) {
  return (
    <button
      className="icon-button"
      type="button"
      data-line="mute"
      aria-pressed={String(call.muted)}
      aria-label={call.muted ? texts.call_unmute : texts.call_mute}
    >
      {call.muted ? <MicOffIcon /> : <MicIcon />}
    </button>
  );
}

/*
 * MusicButton takes the place of the mute button while nobody listens.
 */
function MusicButton({ call, texts }: { call: CallView; texts: CallTexts }) {
  return (
    <button
      className="icon-button"
      type="button"
      data-line="music"
      aria-pressed={String(Boolean(call.quiet))}
      aria-label={call.quiet ? texts.call_music_on : texts.call_music_off}
    >
      {call.quiet ? <MusicOffIcon /> : <MusicIcon />}
    </button>
  );
}

export function Call({ call, texts }: { call: CallView; texts: CallTexts }) {
  if (call.state === "ended") {
    return <Ended call={call} texts={texts} />;
  }

  return (
    <div className="call" data-state={call.state}>
      <span className="orb" aria-hidden="true">
        <i />
      </span>
      <span className="text" role="status">
        <strong>{who(call, texts)}</strong>
        <small>
          {status(call, texts)}
          <time>{call.seconds === undefined ? "" : clock(call.seconds)}</time>
        </small>
      </span>
      {call.state === "waiting" ? <MusicButton call={call} texts={texts} /> : <MuteButton call={call} texts={texts} />}
      <button className="hang-up" type="button" data-line="end" aria-label={texts.call_end}>
        <HangUpIcon />
      </button>
      <p className="call-note">{note(call, texts)}</p>
      {call.state === "waiting" && call.long ? (
        <button className="call-chat" type="button" data-line="chat">
          {texts.call_chat}
        </button>
      ) : null}
    </div>
  );
}
