/*
 * What a visitor hears while they wait for a teammate: a slow, soft loop
 * of eight bars, composed for dimmi and played by the browser itself, so
 * there is no file to load and no licence to keep. It is worked out once,
 * twice in a row, and the second time round repeats: its first notes then
 * carry the echo of the last, and the seam can't be heard.
 */

/*
 * bar is how long one bar takes in seconds, and rate how finely the loop
 * is worked out.
 */
const bar = 3.2;
const rate = 24_000;

/*
 * chords are the eight bars, each a bass note and the notes held over it,
 * and tune the notes plucked on top, by the eighth of the bar.
 */
const chords = [
  [41, 57, 60, 64],
  [45, 55, 60, 64],
  [38, 57, 60, 65],
  [46, 57, 62, 65],
  [41, 57, 60, 67],
  [40, 55, 60, 67],
  [38, 53, 60, 64],
  [36, 58, 62, 64],
];
const tune: [eighth: number, note: number][][] = [
  [
    [0, 72],
    [3, 76],
    [5, 79],
  ],
  [
    [1, 76],
    [4, 72],
  ],
  [
    [0, 77],
    [3, 76],
    [6, 72],
  ],
  [
    [2, 74],
    [5, 69],
  ],
  [
    [0, 72],
    [3, 79],
    [5, 81],
  ],
  [
    [1, 79],
    [4, 76],
  ],
  [
    [0, 77],
    [2, 76],
    [5, 74],
  ],
  [
    [2, 72],
    [6, 70],
  ],
];

/*
 * hertz is how high a note is, counted in half steps as pianos are.
 */
function hertz(note: number): number {
  return 440 * 2 ** ((note - 69) / 12);
}

/*
 * play adds one note that swells over rise and dies away by the end of
 * length.
 */
function play(
  context: BaseAudioContext,
  out: AudioNode,
  {
    note,
    at,
    length,
    rise,
    loud,
    type = "sine",
  }: {
    note: number;
    at: number;
    length: number;
    rise: number;
    loud: number;
    type?: OscillatorType;
  },
): void {
  const tone = context.createOscillator();
  const volume = context.createGain();
  tone.type = type;
  tone.frequency.value = hertz(note);
  volume.gain.setValueAtTime(0, at);
  volume.gain.linearRampToValueAtTime(loud, at + rise);
  volume.gain.setTargetAtTime(0, at + rise, length / 4);
  tone.connect(volume).connect(out);
  tone.start(at);
  tone.stop(at + rise + length);
}

/*
 * compose works the loop out, played twice.
 */
export function compose(): Promise<AudioBuffer> {
  const once = bar * chords.length;
  const context = new OfflineAudioContext(1, Math.ceil(2 * once * rate), rate);
  const soft = context.createBiquadFilter();
  soft.type = "lowpass";
  soft.frequency.value = 1400;
  const echo = context.createDelay(2);
  echo.delayTime.value = (bar / 8) * 3;
  const fading = context.createGain();
  fading.gain.value = 0.35;
  soft.connect(context.destination);
  soft.connect(echo).connect(fading).connect(echo);
  fading.connect(context.destination);

  for (let turn = 0; turn < 2; turn++) {
    chords.forEach(([bass = 0, ...held], i) => {
      const at = turn * once + i * bar;
      play(context, soft, { note: bass, at, length: bar, rise: 0.08, loud: 0.16 });
      for (const note of held) {
        play(context, soft, { note, at, length: bar * 1.2, rise: 0.9, loud: 0.05, type: "triangle" });
      }
      for (const [eighth, note] of tune[i] ?? []) {
        play(context, soft, { note, at: at + (eighth * bar) / 8, length: 1.6, rise: 0.015, loud: 0.09 });
      }
    });
  }

  return context.startRendering();
}

/*
 * hold plays the music through out, faded in, until the function it returns
 * is called.
 */
export function hold(context: AudioContext, out: AudioNode, loudness: number): () => void {
  const volume = context.createGain();
  volume.gain.setValueAtTime(0, context.currentTime);
  volume.connect(out);
  let music: AudioBufferSourceNode | undefined;
  let stopped = false;
  void compose()
    .then((buffer) => {
      if (stopped) {
        return;
      }
      music = context.createBufferSource();
      music.buffer = buffer;
      music.loop = true;
      music.loopStart = buffer.duration / 2;
      music.loopEnd = buffer.duration;
      music.connect(volume);
      volume.gain.setTargetAtTime(loudness, context.currentTime, 0.8);
      music.start(0, music.loopStart);
    })
    .catch(() => undefined);

  return () => {
    stopped = true;
    volume.gain.cancelScheduledValues(context.currentTime);
    volume.gain.setTargetAtTime(0, context.currentTime, 0.15);
    music?.stop(context.currentTime + 1);
  };
}
