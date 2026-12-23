import { connection } from "@fnb/api";
import { useSyncExternalStore } from "react";
import { text } from "./text.ts";

export function useConnection() {
  return useSyncExternalStore(connection.subscribe, connection.get);
}

/** Stays visible while the connection is lost (SRS-0.3.5). */
export function ConnectionBar() {
  const { online, lastUpdate } = useConnection();
  if (online) return null;
  const time = lastUpdate.toLocaleTimeString("vi-VN", { hour: "2-digit", minute: "2-digit" });
  return <div role="alert" className="connection">{text.offline(time)}</div>;
}
