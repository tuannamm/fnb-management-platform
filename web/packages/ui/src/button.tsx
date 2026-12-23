import type { ButtonHTMLAttributes } from "react";
import { useConnection } from "./connection.tsx";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  /** Set for a button that sends data. It is blocked while the connection is lost. */
  sends?: boolean;
};

export function Button({ sends = false, disabled = false, ...rest }: Props) {
  const { online } = useConnection();
  return <button type="button" className="button" {...rest} disabled={disabled || (sends && !online)} />;
}
