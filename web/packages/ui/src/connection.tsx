/** Stub: always reports a working connection. */
export function useConnection(): { online: boolean; lastUpdate: Date | null } {
  return { online: true, lastUpdate: null };
}

export function ConnectionBar() {
  return null;
}
