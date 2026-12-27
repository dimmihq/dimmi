/*
 * The sound of a phone ringing, made on the spot rather than loaded: two
 * soft notes and a pause, over and over, until stopped. The visitor hears
 * it quietly while the team is rung, and a teammate when a call comes in.
 */

/*
 * every is how long one ring and its pause take, in milliseconds.
 */
const every = 3000;

function note(context: AudioContext, hertz: number, after: number, loudness: number): void {
  const at = context.currentTime + after;
  const tone = context.createOscillator();
  const volume = context.createGain();
  tone.frequency.value = hertz;
  volume.gain.setValueAtTime(0, at);
  volume.gain.linearRampToValueAtTime(loudness, at + 0.03);
  volume.gain.setTargetAtTime(0, at + 0.25, 0.12);
  tone.connect(volume).connect(context.destination);
  tone.start(at);
  tone.stop(at + 1);
}

/*
 * chime is the short rise a visitor hears as somebody joins them after a
 * wait.
 */
export function chime(context: AudioContext, loudness: number): void {
  note(context, 523, 0, loudness);
  note(context, 659, 0.12, loudness);
  note(context, 784, 0.24, loudness);
}

/*
 * ring rings until the function it returns is called.
 */
export function ring(context: AudioContext, loudness: number): () => void {
  const once = () => {
    note(context, 659, 0, loudness);
    note(context, 784, 0.35, loudness);
  };
  once();
  const timer = setInterval(once, every);

  return () => clearInterval(timer);
}
