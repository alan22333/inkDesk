type FlushFn = () => Promise<boolean>;

const flushes = new Set<FlushFn>();

/** Registers a flush callback run before the window closes; returns an unregister function. */
export function registerFlush(fn: FlushFn): () => void {
  flushes.add(fn);
  return () => {
    flushes.delete(fn);
  };
}

/** Runs every registered flush in order. Returns false if one could not save. */
export async function flushAll(): Promise<boolean> {
  for (const fn of Array.from(flushes)) {
    try {
      if (!(await fn())) return false;
    } catch {
      return false;
    }
  }
  return true;
}
