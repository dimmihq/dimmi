/*
 * oneAtATime runs the work again for every call, but never two at once: a
 * call made while one runs waits for it, and all that wait share one run.
 */
export function oneAtATime<T>(work: () => Promise<T>): () => Promise<T> {
  let running: Promise<T> | undefined;
  let next: Promise<T> | undefined;

  const start = () => {
    next = undefined;
    const run = work().finally(() => {
      if (running === run) {
        running = undefined;
      }
    });
    running = run;

    return run;
  };

  return () => {
    if (!running) {
      return start();
    }
    next ??= running.then(start, start);

    return next;
  };
}
