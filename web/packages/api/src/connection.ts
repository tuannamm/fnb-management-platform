type Connection = { online: boolean; lastUpdate: Date };

// Opening the page counts as the first update.
let state: Connection = { online: navigator.onLine, lastUpdate: new Date() };
const listeners = new Set<() => void>();

function change(next: Partial<Connection>) {
  state = { ...state, ...next };
  listeners.forEach((tell) => tell());
}

window.addEventListener("online", () => change({ online: true }));
window.addEventListener("offline", () => change({ online: false }));

/** For useSyncExternalStore. */
export const connection = {
  get: () => state,
  subscribe(tell: () => void) {
    listeners.add(tell);
    return () => void listeners.delete(tell);
  },
};

/** Sends a request and remembers when the server last answered well. */
export async function send(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const answer = await fetch(input, init);
  if (answer.ok) change({ lastUpdate: new Date() });
  return answer;
}
