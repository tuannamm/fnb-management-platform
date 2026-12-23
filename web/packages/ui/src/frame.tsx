import type { ReactNode } from "react";
import { ConnectionBar } from "./connection.tsx";
import { text } from "./text.ts";

/** The frame of both applications: skip link, top bar, connection bar and content. */
export function Frame({ product, context, children }: { product: string; context?: ReactNode; children: ReactNode }) {
  return (
    <>
      <a className="skip" href="#content">{text.skip}</a>
      <header className="topbar">
        <strong>{product}</strong>
        <span>{context}</span>
      </header>
      <ConnectionBar />
      <main id="content" tabIndex={-1}>{children}</main>
    </>
  );
}
