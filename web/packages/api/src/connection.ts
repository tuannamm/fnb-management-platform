type Connection = { online: boolean; lastUpdate: Date };

const checkEvery = 5_000;

// Opening the page counts as the first update.
let state: Connection = { online: navigator.onLine, lastUpdate: new Date() };
const listeners = new Set<() => void>();
let nextCheck: ReturnType<typeof setTimeout> | undefined;

function change(next: Partial<Connection>) {
  state = { ...state, ...next };
  listeners.forEach((tell) => tell());
}

function lost() {
  change({ online: false });
  clearTimeout(nextCheck);
  nextCheck = setTimeout(check, checkEvery);
}

/** Asks the server until it answers. It never sends the user's data again (BR-462). */
async function check() {
  clearTimeout(nextCheck);
  const limit = new AbortController();
  const timer = setTimeout(() => limit.abort(), checkEvery);
  const answered = await fetch("/api/v1/health", { signal: limit.signal }).then((answer) => answer.ok, () => false);
  clearTimeout(timer);
  if (answered) change({ online: true });
  else lost();
}

window.addEventListener("offline", lost);
window.addEventListener("online", check);
if (!state.online) lost();

/** For useSyncExternalStore. */
export const connection = {
  get: () => state,
  subscribe(tell: () => void) {
    listeners.add(tell);
    return () => void listeners.delete(tell);
  },
};

/** Sends a request, remembers when the server last answered well and notices when it does not answer at all. */
export async function send(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  try {
    const answer = await fetch(input, init);
    if (answer.ok) change({ lastUpdate: new Date() });
    return answer;
  } catch (error) {
    // Leaving a screen may cancel its requests, which says nothing about the connection.
    if (!(error instanceof DOMException && error.name === "AbortError")) lost();
    throw error;
  }
}
