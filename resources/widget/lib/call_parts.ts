/*
 * A visitor's call as the messenger shows it: the dock under the thread,
 * its buttons, the clock and the light that moves with the voices, and
 * its stylesheet, adopted once into each messenger root. It is a chunk of
 * its own, fetched only once a visitor starts a call. In a preview there
 * is no server, so the dock shows a call that nobody is on.
 */
import { Call, type CallView } from "../components/call";
import { defaults } from "../options";
import styles from "../styles/call.css?inline";
import { Line, type LineUpdate, type Ticket } from "./call/line";
import { type CallTexts, callTexts, problem } from "./call_words";
import type { Live } from "./live";
import { patch } from "./patch";

/*
 * lingers is how long, in milliseconds, a call that ended the usual way
 * stays on show.
 */
const lingers = 4000;

/*
 * patience is how long, in milliseconds, a visitor waits for a teammate
 * before they are offered a reply in the chat instead.
 */
const patience = 5 * 60_000;

/*
 * lines is where the build put the recordings a waiting visitor hears: a
 * directory beside this file, named after what is in it.
 */
declare const __LINES__: string;
const lines = new URL(__LINES__, import.meta.url).href;

const styled = new WeakSet<ShadowRoot>();

export class Calls {
  readonly #root: ShadowRoot;
  readonly #live: Live | undefined;
  readonly #line: Line | undefined;
  #conversation: string | undefined;
  #view: CallView = { state: "connecting", muted: false };
  #began: number | undefined;
  #waiting: number | undefined;
  #clock: ReturnType<typeof setInterval> | undefined;
  #hidden = false;
  #chat = false;

  constructor(root: ShadowRoot, live: Live | undefined, conversation: string | undefined) {
    this.#root = root;
    this.#live = live;
    this.#conversation = conversation;
    if (live) {
      this.#line = new Line({
        offers: true,
        lines,
        ticket: () => ticket(live, this.#conversation),
        again: (call) => back(live, call),
        update: (update) => this.#update(update),
        conversation: (id) => {
          this.#conversation = id;
          void live.called(id);
        },
      });
    }
    this.#adopt();
  }

  /*
   * active reports whether the call is still going on.
   */
  get active(): boolean {
    return this.#view.state !== "ended";
  }

  /*
   * conversation is where the call is written down, once it is known.
   */
  get conversation(): string | undefined {
    return this.#conversation;
  }

  async start(): Promise<void> {
    this.#root.addEventListener("click", this.#pressed);
    this.#clock = setInterval(() => this.draw(), 1000);
    this.draw();
    this.#move();
    await this.#line?.start();
    if (!this.#line) {
      this.#update({ state: "agent" });
    }
  }

  /*
   * draw shows the call as it stands.
   */
  draw(): void {
    const messenger = this.#root.firstElementChild as HTMLElement | null;
    const slot = messenger?.querySelector<HTMLElement>('[data-target="call"]');
    if (!messenger || !slot) {
      return;
    }
    if (this.#hidden) {
      messenger.removeAttribute("data-calling");
      slot.replaceChildren();
      return;
    }
    messenger.dataset.calling = String(this.active);
    if (this.#began !== undefined && this.active) {
      this.#view.seconds = Math.floor((performance.now() - this.#began) / 1000);
    }
    this.#view.long = this.#waiting !== undefined && performance.now() - this.#waiting >= patience;
    patch(slot, String(Call({ call: this.#view, texts: this.#texts })), false);
  }

  get #texts(): CallTexts {
    return { ...callTexts, ...(this.#live?.texts ?? defaults.texts) };
  }

  readonly #pressed = (event: Event) => {
    const button = event.target instanceof Element ? event.target.closest<HTMLElement>("[data-line]") : null;
    const pressed = button?.dataset.line;
    if (pressed === "mute") {
      this.#view.muted = !this.#view.muted;
      this.#line?.mute(this.#view.muted);
      this.draw();
    } else if (pressed === "music") {
      this.#view.quiet = !this.#view.quiet;
      this.#line?.quiet(this.#view.quiet);
      this.draw();
    } else if (pressed === "end") {
      this.#line?.hangUp();
      if (!this.#line) {
        this.#update({ state: "ended" });
      }
    } else if (pressed === "chat") {
      this.#chat = true;
      this.#line?.hangUp();
    } else if (pressed === "dismiss") {
      this.#dismiss();
    }
  };

  #update(update: LineUpdate): void {
    this.#view = { ...this.#view, ...update };
    if (update.state === "agent") {
      this.#began ??= performance.now();
    }
    if (update.state === "waiting") {
      this.#waiting ??= performance.now();
    }
    if (update.state === "ended" && this.#chat) {
      this.#view.reason = "chat";
    }
    this.draw();
    if (update.state !== "ended") {
      return;
    }
    clearInterval(this.#clock);
    void this.#live?.reloadConversations();
    if (!problem(this.#view.reason, this.#texts)) {
      setTimeout(() => this.#dismiss(), lingers);
    }
  }

  #dismiss(): void {
    if (!this.#hidden) {
      this.#root.removeEventListener("click", this.#pressed);
      this.#hidden = true;
      this.draw();
    }
  }

  /*
   * move lets the light follow whoever is speaking.
   */
  #move(): void {
    if (!this.active) {
      return;
    }
    const orb = this.#root.querySelector<HTMLElement>(".orb");
    const { me, them } = this.#line?.level() ?? { me: 0, them: 0 };
    orb?.style.setProperty("--them", them.toFixed(2));
    orb?.style.setProperty("--me", me.toFixed(2));
    requestAnimationFrame(() => this.#move());
  }

  #adopt(): void {
    if (styled.has(this.#root)) {
      return;
    }
    const sheet = new CSSStyleSheet();
    sheet.replaceSync(styles);
    this.#root.adoptedStyleSheets = [...this.#root.adoptedStyleSheets, sheet];
    styled.add(this.#root);
  }
}

/*
 * ticket asks the server for a call in the conversation, or in a new one.
 */
async function ticket(live: Live, conversation: string | undefined): Promise<Ticket> {
  await live.ensure();
  const res = await live.http.post<{ data: Ticket }>("/calls", { conversation_id: conversation });

  return res.data;
}

/*
 * back asks the server for the way back to a call the visitor waits in.
 */
async function back(live: Live, call: string): Promise<Ticket> {
  const res = await live.http.post<{ data: Ticket }>("/calls", { call_id: call });

  return res.data;
}
