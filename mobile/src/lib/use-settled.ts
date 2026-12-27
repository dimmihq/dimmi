import { useEffect, useState } from "react";

/*
 * useSettled follows a value once it stops changing, so a search asks the
 * server when the person pauses rather than at every letter.
 */
export function useSettled<T>(value: T, delay = 250): T {
  const [settled, setSettled] = useState(value);

  useEffect(() => {
    const timer = setTimeout(() => setSettled(value), delay);

    return () => clearTimeout(timer);
  }, [value, delay]);

  return settled;
}
