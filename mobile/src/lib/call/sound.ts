/*
 * The phone's side of a call: its microphone, where the other person's
 * voice comes out, and the connection that carries both. The WebRTC
 * library loads with the first call, since most openings of the app never
 * make one.
 */
import type { MediaStream } from "@livekit/react-native-webrtc";
import { Platform } from "react-native";

import { phoneSpeaker, rings } from "./phone";
import { type Format, formatOf, framesOf, Resampler, samplesIn } from "./samples";

type LiveKit = typeof import("@livekit/react-native");

let library: Promise<LiveKit> | undefined;

function load(): Promise<LiveKit> {
  library ??= import("@livekit/react-native").then((livekit) => {
    livekit.registerGlobals({ autoConfigureAudioSession: false });
    // A call starts at the ear, as a phone's does.
    livekit.setupIOSAudioManagement(false);

    return livekit;
  });

  return library;
}

/*
 * openMicrophone asks for the microphone and gets the phone ready for a
 * call. It throws when the person refuses.
 */
export async function openMicrophone(): Promise<MediaStream> {
  const { AudioSession, AndroidAudioTypePresets } = await load();
  const { mediaDevices } = await import("@livekit/react-native-webrtc");
  const microphone = await mediaDevices.getUserMedia({ audio: true, video: false });
  if (rings) {
    // The phone's own call screen turns the sound on and says where it goes.
    return microphone;
  }
  await AudioSession.configureAudio({
    android: {
      preferredOutputList: ["bluetooth", "headset", "earpiece", "speaker"],
      audioTypeOptions: AndroidAudioTypePresets.communication,
    },
    ios: { defaultOutput: "earpiece" },
  });
  await AudioSession.startAudioSession();

  return microphone;
}

export async function connectionTo(iceServers: RTCIceServer[]) {
  const { RTCPeerConnection } = await import("@livekit/react-native-webrtc");

  return new RTCPeerConnection({
    iceServers: iceServers as never,
    iceTransportPolicy: iceServers.length > 0 ? "relay" : "all",
  });
}

export type Connection = Awaited<ReturnType<typeof connectionTo>>;

/*
 * loudspeaker moves the other person's voice between the ear and the
 * loudspeaker.
 */
export async function loudspeaker(on: boolean) {
  if (rings) {
    phoneSpeaker(on);
    return;
  }
  const { AudioSession } = await load();
  if (Platform.OS === "ios") {
    await AudioSession.selectAudioOutput(on ? "force_speaker" : "default");
    return;
  }
  const outputs = await AudioSession.getAudioOutputs();
  const quiet = ["bluetooth", "headset", "earpiece"].find((output) => outputs.includes(output));
  await AudioSession.selectAudioOutput(on ? "speaker" : (quiet ?? "speaker"));
}

const collectEvery = 100;
const learnFor = 1000;

/*
 * hear hands on what the microphone picks up, ready for the server, until
 * the function it returns is called. The first second waits until the
 * phone's format is known.
 */
export async function hear(microphone: MediaStream, onFrame: (frame: ArrayBuffer) => void): Promise<() => void> {
  const { MediaRecorder } = await load();
  const recorder = new MediaRecorder(microphone);
  let began = 0;
  let resampler: Resampler | undefined;
  let early: Int16Array[] = [];
  const pass = (samples: Int16Array) => {
    for (const frame of framesOf(resampler?.push(samples) ?? new Int16Array())) {
      onFrame(frame);
    }
  };
  const learn = (samples: Int16Array) => {
    if (samples.length === 0) {
      return;
    }
    if (began === 0) {
      // What gathered before the clock started would make the rate look higher.
      began = Date.now();
      return;
    }
    early.push(samples);
    const passed = Date.now() - began;
    if (passed >= learnFor) {
      const format: Format = formatOf(
        early.reduce((sum, piece) => sum + piece.length, 0),
        passed,
      );
      resampler = new Resampler(format);
      early.forEach(pass);
      early = [];
    }
  };
  recorder.ondataavailable = (event: unknown) => {
    const samples = samplesIn((event as { data: { byteArray: Uint8Array } }).data.byteArray);
    if (resampler) {
      pass(samples);
    } else {
      learn(samples);
    }
  };
  recorder.start();
  const timer = setInterval(() => recorder.requestData(), collectEvery);

  return () => {
    clearInterval(timer);
    recorder.stop();
  };
}

export async function letGo(microphone: MediaStream | undefined) {
  for (const track of microphone?.getTracks() ?? []) {
    track.stop();
  }
  if (!rings) {
    const { AudioSession } = await load();
    await AudioSession.stopAudioSession();
  }
}
