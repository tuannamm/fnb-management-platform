import type { ButtonHTMLAttributes } from "react";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  /** Set for a button that sends data. */
  sends?: boolean;
};

export function Button({ sends: _, ...rest }: Props) {
  return <button type="button" className="button" {...rest} />;
}
