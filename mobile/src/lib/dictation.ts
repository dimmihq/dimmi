/*
 * Speaking instead of typing, with the phone's own transcriber. Words
 * land in the text as they are heard and stay there to be checked; only
 * the person sends them.
 */
import { ExpoSpeechRecognitionModule, useSpeechRecognitionEvent } from "expo-speech-recognition";
import { useEffect, useRef, useState } from "react";

import { deviceLanguage } from "./language";
import { showToast } from "./toast";

/*
 * joined puts what was heard after what was written.
 */
export function joined(before: string, heard: string): string {
  const words = heard.trim();
  if (words === "") {
    return before;
  }

  return before === "" || /\s$/.test(before) ? before + words : `${before} ${words}`;
}

const failures: Record<string, string> = {
  "not-allowed": "Allow the microphone and speech recognition for dimmi in your phone’s settings.",
  "service-not-allowed": "Dictation isn’t available on this phone.",
  "language-not-supported": "Your phone can’t transcribe its language yet.",
  network: "Dictation needs a connection right now.",
  "audio-capture": "The microphone is busy.",
};

export interface Dictation {
  listening: boolean;
  start: () => void;
  stop: () => void;
}

/*
 * useDictation listens for one text at a time. The phone reports to every
 * screen that is mounted, so only the one that started pays attention.
 */
export function useDictation(text: string, onText: (text: string) => void): Dictation {
  const [listening, setListening] = useState(false);
  const active = useRef(false);
  const before = useRef("");
  const end = () => {
    active.current = false;
    setListening(false);
  };

  useSpeechRecognitionEvent("result", (event) => {
    const heard = event.results[0]?.transcript;
    if (!active.current || heard === undefined) {
      return;
    }
    const next = joined(before.current, heard);
    onText(next);
    if (event.isFinal) {
      before.current = next;
    }
  });
  useSpeechRecognitionEvent("end", end);
  useSpeechRecognitionEvent("error", (event) => {
    const words = failures[event.error];
    if (active.current && words) {
      showToast(words);
    }
    end();
  });
  useEffect(
    () => () => {
      if (active.current) {
        ExpoSpeechRecognitionModule.abort();
      }
    },
    [],
  );

  const start = async () => {
    const { granted } = await ExpoSpeechRecognitionModule.requestPermissionsAsync();
    if (!granted) {
      showToast(failures["not-allowed"] ?? "");
      return;
    }
    before.current = text;
    active.current = true;
    setListening(true);
    ExpoSpeechRecognitionModule.start({
      lang: deviceLanguage(),
      interimResults: true,
      continuous: true,
      addsPunctuation: true,
    });
  };

  return {
    listening,
    start: () => {
      start().catch(() => {
        end();
        showToast(failures["service-not-allowed"] ?? "");
      });
    },
    stop: () => {
      if (active.current) {
        ExpoSpeechRecognitionModule.stop();
      }
    },
  };
}
