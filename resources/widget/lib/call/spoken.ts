/*
 * Tells a waiting visitor out loud where they stand, over the music. The
 * lines were recorded once, a file each, and come with the messenger, so
 * saying them costs nothing. A line that can't be loaded is skipped: the
 * screen says the same.
 */

/*
 * farthest is the last place there is a line for, and longest the longest
 * wait, by its fewest minutes.
 */
const farthest = 50;
const longest = 25;

/*
 * apart is the least time in milliseconds between two moments that
 * something is said, and patience how long after the last one the visitor
 * is asked to stay on the line when nothing changed.
 */
const apart = 20_000;
const patience = 60_000;

/*
 * gap is the pause in seconds before each line, short enough that a place
 * and its wait sound like one sentence after another.
 */
const gap = 0.25;

/*
 * under is how loud the music stays while a line is said, from 0 to 1.
 */
const under = 0.25;

/*
 * Standing is where the visitor stands: the voice that says it, their
 * place and the fewest minutes they will wait.
 */
export interface Standing {
  voice?: string;
  place?: number;
  minutes?: number;
}

/*
 * spoken picks the lines that say where the visitor stands.
 */
export function spoken({ place = 0, minutes }: Standing): string[] {
  if (place < 1 || place > farthest) {
    return ["stay"];
  }
  const said = [place === 1 ? "next" : `place-${place}`];
  if (minutes !== undefined && minutes <= longest) {
    said.push(`wait-${minutes}`);
  }

  return said;
}

export class Announcer {
  readonly #context: AudioContext;
  readonly #lines: string;
  readonly #music: GainNode;
  readonly #timer: ReturnType<typeof setInterval>;
  #standing: Standing;
  #place: number | undefined;
  #last = Number.NEGATIVE_INFINITY;
  #speaking = false;
  #stopped = false;
  #source: AudioBufferSourceNode | undefined;

  /*
   * lines is the address of the recordings, and music what the music plays
   * through, turned down while a line is said.
   */
  constructor(context: AudioContext, lines: string, music: GainNode, standing: Standing) {
    this.#context = context;
    this.#lines = lines;
    this.#music = music;
    this.#standing = standing;
    this.#timer = setInterval(() => this.#look(), 1000);
  }

  /*
   * stands takes in where the visitor stands now, and says it when its
   * turn comes.
   */
  stands(standing: Standing): void {
    this.#standing = standing;
  }

  stop(): void {
    this.#stopped = true;
    clearInterval(this.#timer);
    this.#source?.stop();
  }

  #look(): void {
    const since = performance.now() - this.#last;
    const moved = this.#standing.place !== this.#place;
    if (this.#speaking || !this.#standing.voice || since < (moved ? apart : patience)) {
      return;
    }
    this.#place = this.#standing.place;
    void this.#say(this.#standing.voice, moved ? spoken(this.#standing) : ["stay"]);
  }

  async #say(voice: string, names: string[]): Promise<void> {
    this.#speaking = true;
    try {
      const sounds = await Promise.all(names.map((name) => this.#load(voice, name)));
      this.#duck(under);
      for (const sound of sounds) {
        await this.#play(sound);
      }
    } catch {
      // The screen says it too.
    }
    this.#duck(1);
    this.#last = performance.now();
    this.#speaking = false;
  }

  async #load(voice: string, name: string): Promise<AudioBuffer> {
    const answer = await fetch(`${this.#lines}/${voice}/${name}.mp3`);
    if (!answer.ok) {
      throw new Error(`no line ${name}`);
    }

    return this.#context.decodeAudioData(await answer.arrayBuffer());
  }

  #play(sound: AudioBuffer): Promise<void> {
    if (this.#stopped) {
      return Promise.resolve();
    }

    return new Promise((done) => {
      this.#source = this.#context.createBufferSource();
      this.#source.buffer = sound;
      this.#source.connect(this.#context.destination);
      this.#source.onended = () => done();
      this.#source.start(this.#context.currentTime + gap);
    });
  }

  #duck(loudness: number): void {
    if (!this.#stopped) {
      this.#music.gain.setTargetAtTime(loudness, this.#context.currentTime, 0.2);
    }
  }
}
