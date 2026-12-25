/*
 * One sound at a time: starting another, or leaving the page, stops the
 * one that plays.
 */
import { useCallback, useEffect, useRef, useState } from "react";

import { toast } from "@/components/base/toast/toast";
import { refusal } from "@/features/ai/use-agent";

export function useSound() {
  const [playing, setPlaying] = useState<string | null>(null);
  const audio = useRef<HTMLAudioElement | null>(null);
  const wanted = useRef<string | null>(null);

  const stop = useCallback(() => {
    wanted.current = null;
    setPlaying(null);
    if (audio.current) {
      audio.current.pause();
      URL.revokeObjectURL(audio.current.src);
      audio.current = null;
    }
  }, []);

  useEffect(() => stop, [stop]);

  const toggle = async (key: string, load: () => Promise<Blob>) => {
    const again = wanted.current === key;
    stop();
    if (again) {
      return;
    }
    wanted.current = key;
    setPlaying(key);
    try {
      const sound = new Audio(URL.createObjectURL(await load()));
      if (wanted.current !== key) {
        return;
      }
      audio.current = sound;
      sound.addEventListener("ended", stop);
      await sound.play();
    } catch (error) {
      if (wanted.current === key) {
        stop();
        toast.error("This sound can't be played", { description: refusal(error, "Try again.") });
      }
    }
  };

  return { playing, toggle, stop };
}
