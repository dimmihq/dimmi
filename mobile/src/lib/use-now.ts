import { useEffect, useState } from "react";

/*
 * useNow is the time, moving on every half minute, so waits and deadlines
 * on screen stay true.
 */
export function useNow(): number {
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 30_000);

    return () => clearInterval(timer);
  }, []);

  return now;
}
