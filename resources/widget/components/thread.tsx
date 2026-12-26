/*
 * A conversation's messages, grouped by sender the way people read chat:
 * one name and face over a run of bubbles from the same person and one
 * time under it. Visitors' bubbles sit on the right in the brand color, the
 * team's and the agent's on the left, the agent marked as AI with the
 * articles it drew on. Text, files, images and voice notes each have their
 * own bubble. An action the agent asks to run comes as a card the visitor
 * confirms or cancels, then says where it stands, such as waiting for the
 * team to approve. A voice call leaves a quiet line where it started, where
 * a teammate joined and where it ended. The sample thread and every message a visitor sends render
 * through these components, so they always look alike.
 */
import { raw } from "widget-jsx/jsx-runtime";

import type { ActionCard, Attachment, Message, Source } from "../content";
import { markdown } from "../lib/markdown";
import { type ActionTexts, type AiTexts, actionTexts, aiTexts } from "../text";
import { AiBadge } from "./ai-badge";
import {
  BookIcon,
  CheckIcon,
  ChevronRightIcon,
  ClockIcon,
  CloseIcon,
  DownloadIcon,
  ExternalIcon,
  FileIcon,
  ImageIcon,
  PauseIcon,
  PlayIcon,
} from "./icons";
import { Waveform } from "./wave";

/*
 * VoiceBubble is a voice note's player, playing the recording once it has
 * an address. A click on the waveform jumps to that point.
 */
function VoiceBubble({ attachment }: { attachment: Attachment }) {
  return (
    <div className="bubble voice" data-controller="voice" data-length={attachment.duration ?? "0:05"}>
      <button className="play" type="button" data-action="click->toggle" aria-label="Play voice note">
        <PlayIcon />
        <PauseIcon />
      </button>
      <span className="wave-hit" data-action="click->seek">
        <Waveform />
      </span>
      <time>{attachment.duration ?? "0:00"}</time>
      {attachment.url ? (
        <audio src={attachment.url} preload="metadata">
          <track kind="captions" />
        </audio>
      ) : null}
    </div>
  );
}

/*
 * ImageBubble shows the picture itself once it has an address, sized from
 * its stored dimensions so the thread does not jump when it loads, and
 * opens it across the messenger when clicked. Until then, and in a preview, it shows
 * the placeholder.
 */
function ImageBubble({ attachment }: { attachment: Attachment }) {
  if (!attachment.url) {
    return (
      <figure className="bubble photo">
        <span className="shot">
          <ImageIcon />
        </span>
        <figcaption>{attachment.name}</figcaption>
      </figure>
    );
  }

  return (
    <figure className="bubble photo">
      <a
        className="shot picture"
        href={attachment.url}
        target="_blank"
        rel="noopener noreferrer"
        data-action="click->view"
      >
        <img
          src={attachment.url}
          alt={attachment.name}
          loading="lazy"
          width={attachment.width}
          height={attachment.height}
        />
      </a>
    </figure>
  );
}

function FileBubble({ attachment }: { attachment: Attachment }) {
  return (
    <div className="bubble file">
      <span className="file-icon">
        <FileIcon />
      </span>
      <span className="text">
        <strong>{attachment.name}</strong>
        <small>{attachment.size}</small>
      </span>
      {attachment.url ? (
        <a
          className="icon-button"
          href={attachment.url}
          download={attachment.name}
          target="_blank"
          rel="noopener noreferrer"
          aria-label={`Download ${attachment.name}`}
        >
          <DownloadIcon />
        </a>
      ) : null}
    </div>
  );
}

function AttachmentBubble({ attachment }: { attachment: Attachment }) {
  if (attachment.kind === "voice") {
    return <VoiceBubble attachment={attachment} />;
  }

  return attachment.kind === "image" ? <ImageBubble attachment={attachment} /> : <FileBubble attachment={attachment} />;
}

/*
 * keyOf names a message for the patch that keeps unchanged messages in
 * place.
 */
function keyOf(message: Message): string {
  return message.key ?? message.id ?? `${message.at}-${message.body ?? message.attachment?.name ?? ""}`;
}

/*
 * ArticleCard is a help article as a card under a message: its title, a
 * line or two of what it says, and the whole card to tap. An article the
 * messenger has opens in place; anything else opens its address in a new
 * tab, which is also where a messenger without the article sends it.
 */
function ArticleCard({ title, summary, slug, url }: { title: string; summary?: string; slug?: string; url?: string }) {
  const open = slug ? `article:${slug}` : undefined;
  const body = (
    <>
      <span className="row-icon">
        <BookIcon />
      </span>
      <span className="text">
        <strong>{title}</strong>
        {summary ? <small>{summary}</small> : null}
      </span>
      {open ? <ChevronRightIcon /> : <ExternalIcon />}
    </>
  );

  if (url) {
    return (
      <a
        className="row card article"
        href={url}
        target="_blank"
        rel="noopener noreferrer"
        data-action="click->cite"
        data-open={open}
      >
        {body}
      </a>
    );
  }

  return open ? (
    <button className="row card article" type="button" data-action="click->visit" data-open={open}>
      {body}
    </button>
  ) : (
    <div className="row card article">{body}</div>
  );
}

/*
 * shownSources is how many cited articles show as cards before the rest
 * fold under a "more" line.
 */
const shownSources = 3;

/*
 * Sources are the articles an answer cites, as cards under its bubble.
 */
function Sources({ message, texts }: { message: Message; texts: ActionTexts }) {
  const sources = message.sources ?? [];
  if (sources.length === 0) {
    return raw("");
  }
  const card = (source: Source) => (
    <ArticleCard title={source.title} summary={source.excerpt} slug={source.slug} url={source.url} key={source.title} />
  );
  const rest = sources.slice(shownSources);

  return (
    <div className="sources" data-key={`${keyOf(message)}:sources`}>
      {sources.slice(0, shownSources).map(card)}
      {rest.length > 0 ? (
        <details className="sources-more">
          <summary>{texts.moreSources.replace("{count}", String(rest.length))}</summary>
          {rest.map(card)}
        </details>
      ) : null}
    </div>
  );
}

function StateLine({ action, texts }: { action: ActionCard; texts: ActionTexts }) {
  const label =
    action.state === "ask" || action.state === "sending" || action.state === "verify" ? "" : texts[action.state];
  const icon = action.state === "waiting" ? <ClockIcon /> : action.state === "done" ? <CheckIcon /> : <CloseIcon />;

  return (
    <p className="action-state" data-state={action.state} role="status">
      {icon}
      {label}
    </p>
  );
}

/*
 * ActionBlock is the card of an action the visitor confirms, or the line
 * saying where a call stands once they did. While a choice is sending,
 * both buttons wait and the pressed one spins.
 */
export function ActionBlock({ action, texts }: { action: ActionCard; texts: ActionTexts }) {
  if (action.state === "verify") {
    return <VerifyBlock action={action} texts={texts} />;
  }
  const asking = action.state === "ask" || action.state === "sending";
  const busy = action.state === "sending";
  if (!action.card) {
    return asking ? raw("") : <StateLine action={action} texts={texts} />;
  }

  return (
    <div className="action-card" data-key={`action:${action.id}`} data-state={action.state} aria-busy={busy}>
      {action.text ? <p className="action-text">{action.text}</p> : null}
      {action.details.length > 0 ? (
        <dl className="action-details">
          {action.details.map((detail) => (
            <div key={detail.label}>
              <dt>{detail.label}</dt>
              <dd>{detail.value}</dd>
            </div>
          ))}
        </dl>
      ) : null}
      {asking ? (
        <span className="action-buttons">
          <button
            type="button"
            className="button primary"
            data-call={action.id}
            data-decision="confirmed"
            disabled={busy}
          >
            {busy ? <span className="spinner" aria-hidden="true" /> : null}
            {texts.confirm}
          </button>
          <button type="button" className="button quiet" data-call={action.id} data-decision="canceled" disabled={busy}>
            {texts.cancel}
          </button>
        </span>
      ) : (
        <StateLine action={action} texts={texts} />
      )}
    </div>
  );
}

/*
 * VerifyBlock asks the visitor to confirm their email before an action
 * bound to it runs: the address first, then the code mailed to it. The
 * code goes to the server from this form, never as a chat message, so
 * it is never in the transcript or in front of the agent.
 */
function VerifyBlock({ action, texts }: { action: ActionCard; texts: ActionTexts }) {
  const step = action.verify ?? { step: "email", email: "" };
  const busy = step.busy === true;

  return (
    <div className="action-card verify" data-key={`action:${action.id}`} data-state="verify" aria-busy={busy}>
      {action.title ? <p className="action-text">{action.title}</p> : null}
      {step.step === "email" ? (
        <form className="verify-form" data-verify-call={action.id} data-verify-step="email">
          <p className="verify-intro">{texts.verifyIntro}</p>
          <span className="row">
            <label className="field">
              <input
                type="email"
                name="value"
                required
                autoComplete="email"
                aria-label={texts.verifyEmail}
                value={step.email}
              />
            </label>
            <button className="button primary" type="submit" disabled={busy}>
              {busy ? <span className="spinner" aria-hidden="true" /> : null}
              {texts.verifySend}
            </button>
          </span>
        </form>
      ) : (
        <form className="verify-form" data-verify-call={action.id} data-verify-step="code">
          <p className="verify-intro">{texts.verifySent.replace("{email}", step.masked ?? step.email)}</p>
          <span className="row">
            <label className="field">
              <input
                type="text"
                name="value"
                required
                inputMode="numeric"
                autoComplete="one-time-code"
                pattern="[0-9]{6}"
                maxLength={6}
                aria-label={texts.verifyCode}
              />
            </label>
            <button className="button primary" type="submit" disabled={busy}>
              {busy ? <span className="spinner" aria-hidden="true" /> : null}
              {texts.verifySubmit}
            </button>
          </span>
          <span className="verify-links">
            <button type="button" className="link" data-verify-call={action.id} data-verify-again="resend">
              {texts.verifyResend}
            </button>
            <button type="button" className="link" data-verify-call={action.id} data-verify-again="other">
              {texts.verifyOther}
            </button>
          </span>
        </form>
      )}
      {step.error ? (
        <p className="verify-error" role="alert">
          {step.error}
        </p>
      ) : null}
      <span className="action-buttons">
        <button type="button" className="button quiet" data-call={action.id} data-decision="canceled" disabled={busy}>
          {texts.cancel}
        </button>
      </span>
    </div>
  );
}

/*
 * spoken is the message's text without the question its action card
 * already asks, so the visitor never reads it twice.
 */
function spoken(message: Message): string | undefined {
  const body = message.body?.trim();
  const question = message.action?.card ? message.action.text.trim() : "";
  if (!body || !question || !body.endsWith(question)) {
    return message.body;
  }

  return body.slice(0, -question.length).trim() || undefined;
}

/*
 * ArticleAnswer is the help article a workflow answered with: a card the
 * visitor taps to read it in the messenger.
 */
function ArticleAnswer({ message }: { message: Message }) {
  const article = message.article;
  if (!article) {
    return raw("");
  }

  return (
    <div className="bubble-wrap" data-key={`${keyOf(message)}:article`}>
      <ArticleCard title={article.title} summary={article.summary} slug={article.slug} />
    </div>
  );
}

/*
 * Choices are the answers a question offers, as buttons the visitor taps.
 * They show under the last message alone: once the visitor has answered,
 * the question is behind them and its buttons go.
 */
function Choices({ message }: { message: Message }) {
  const choices = message.choices ?? [];
  if (choices.length === 0) {
    return raw("");
  }

  return (
    <div className="choices" data-key={`${keyOf(message)}:choices`}>
      {choices.map((choice, index) => (
        <button
          className="choice"
          type="button"
          data-action="click->choose"
          data-choice={choice.id}
          data-label={choice.label}
          style={`--step:${index}`}
          key={choice.id || choice.label}
        >
          {choice.label}
        </button>
      ))}
    </div>
  );
}

function Bubble({ message, texts }: { message: Message; texts: ActionTexts }) {
  const key = keyOf(message);
  const body = spoken(message);

  return (
    <>
      {body ? (
        <div
          className={message.from === "visitor" ? "bubble" : "bubble rich"}
          data-key={`${key}:body`}
          data-state={message.state}
        >
          {message.from === "visitor" ? body : raw(markdown(body))}
        </div>
      ) : null}
      <Sources message={message} texts={texts} />
      {message.attachment ? (
        <div className="bubble-wrap" data-key={`${key}:file`}>
          <AttachmentBubble attachment={message.attachment} />
        </div>
      ) : null}
      {message.article ? <ArticleAnswer message={message} /> : null}
      {message.action ? <ActionBlock action={message.action} texts={texts} /> : null}
    </>
  );
}

function Byline({ who, when, team, ai }: { who: Message; when: string; team?: string; ai: AiTexts }) {
  const agent = who.from === "agent";
  const name = who.from === "visitor" ? "" : (who.author ?? team ?? "");

  return (
    <p className="byline">
      {name ? <span>{name}</span> : null}
      {agent ? <AiBadge texts={ai} /> : null}
      {when ? <time>{when}</time> : null}
    </p>
  );
}

export function Said({
  messages,
  texts = actionTexts,
  team,
  ai = aiTexts,
  quiet,
}: {
  messages: Message[];
  texts?: ActionTexts;
  team?: string;
  ai?: AiTexts;
  /*
   * quiet leaves the byline out, for the visitor's latest messages,
   * whose time the delivery line under them carries.
   */
  quiet?: boolean;
}) {
  const [first] = messages;
  const last = messages.at(-1);
  if (!first || !last) {
    return raw("");
  }

  return (
    <div className="said" data-from={first.from} data-key={`said:${keyOf(first)}`}>
      <div className="bubbles">
        {messages.map((message) => (
          <Bubble message={message} texts={texts} key={`${message.at}-${message.body ?? message.attachment?.name}`} />
        ))}
      </div>
      {quiet ? null : <Byline who={first} when={last.at} team={team} ai={ai} />}
    </div>
  );
}

/*
 * runs groups consecutive messages from the same sender.
 */
function runs(messages: Message[]): Message[][] {
  const grouped: Message[][] = [];
  for (const message of messages) {
    const run = grouped.at(-1);
    const previous = run?.[0];
    if (run && previous?.from === message.from && previous.author === message.author) {
      run.push(message);
    } else {
      grouped.push([message]);
    }
  }

  return grouped;
}

/*
 * callWords are the lines about a call in English, for a server that
 * sends none of its own.
 */
const callWords: Record<string, string> = {
  call_started: "Call started",
  call_joined: "{name} joined the call",
  call_ended: "Call ended",
  call_missed: "Nobody picked up",
  call_waited: "Waited {time}",
};

/*
 * length writes how long a call ran the way a phone does: 0:07, 12:40.
 */
function length(seconds: number): string {
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

/*
 * callLine says what happened on a call, its parts set apart by dots.
 */
function callLine({ at, author, call }: Message, texts: Record<string, string>): string {
  const word = (key: string) => texts[key] || callWords[key] || "";
  if (call?.step === "started") {
    return [word("call_started"), at].filter(Boolean).join(" · ");
  }
  if (call?.step === "answered") {
    return word("call_joined").replace("{name}", author ?? "");
  }

  return [
    word("call_ended"),
    call?.seconds === undefined ? "" : length(call.seconds),
    call?.waited ? word("call_waited").replace("{time}", length(call.waited)) : "",
    call?.missed ? word("call_missed") : "",
  ]
    .filter(Boolean)
    .join(" · ");
}

/*
 * CallLines are the lines about calls that follow each other in a thread.
 */
function CallLines({ messages, texts }: { messages: Message[]; texts: Record<string, string> }) {
  return (
    <>
      {messages.map((message) => (
        <p className="call-line" data-key={`call:${keyOf(message)}`} key={keyOf(message)}>
          <span>{callLine(message, texts)}</span>
        </p>
      ))}
    </>
  );
}

export function Thread({
  messages,
  texts = actionTexts,
  team,
  ai = aiTexts,
  delivered,
  calls = callWords,
}: {
  messages: Message[];
  texts?: ActionTexts;
  team?: string;
  ai?: AiTexts;
  /* calls are the words of the lines about calls. */
  calls?: Record<string, string>;
  /*
   * delivered says a delivery line follows the thread, so the last run
   * of messages leaves its time to it.
   */
  delivered?: boolean;
}) {
  const last = messages.filter((message) => message.from !== "call").at(-1);
  const grouped = runs(messages);

  return (
    <>
      {grouped.map((run, index) =>
        run[0]?.from === "call" ? (
          <CallLines messages={run} texts={calls} key={`call-${keyOf(run[0])}`} />
        ) : (
          <Said
            messages={run}
            texts={texts}
            team={team}
            ai={ai}
            quiet={delivered && index === grouped.length - 1}
            key={`${run[0]?.at}-${run[0]?.from}-${run.length}`}
          />
        ),
      )}
      {last ? <Choices message={last} /> : null}
    </>
  );
}

export function Typing() {
  return (
    <div className="said" data-from="team" data-typing data-key="typing">
      <div className="bubbles">
        <div className="bubble dots" role="status" aria-label="Typing">
          <i />
          <i />
          <i />
        </div>
      </div>
    </div>
  );
}

/*
 * deliveryWords are the delivery lines in English, for a server that
 * sends none of its own.
 */
const deliveryWords: Record<string, string> = {
  seen: "Seen",
  delivery_sending: "Sending…",
  delivery_sent: "Sent",
  delivery_failed: "Not delivered",
  delivery_retry: "Try again",
};

/*
 * Delivery is the line under the visitor's latest message: when they
 * sent it, then sending, sent, seen by the team, or not delivered with a
 * button that sends it again.
 */
export function Delivery({
  state,
  texts,
  retry,
  when,
}: {
  state: "sending" | "sent" | "seen" | "failed";
  texts: Record<string, string>;
  retry?: string;
  when?: string;
}) {
  const word = (key: string) => texts[key] || deliveryWords[key];

  return (
    <p className="seen delivery" data-delivery={state} data-key="delivery" role="status">
      {when ? <time>{when} · </time> : null}
      {word(state === "seen" ? "seen" : `delivery_${state}`)}
      {state === "failed" && retry ? (
        <button type="button" className="retry" data-retry={retry}>
          {word("delivery_retry")}
        </button>
      ) : null}
    </p>
  );
}
