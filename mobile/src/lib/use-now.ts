import { useEffect, useState } from "react";

/*
 * useNow is the time, moving on every half minute or as often as asked, so
 * waits and deadlines on screen stay true.
 */
export function useNow(every = 30_000): number {
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), every);

    return () => clearInterval(timer);
  }, [every]);

  return now;
}
