import { pill } from "./style";
import type { PillProps } from "./type";

/** A short label in a rounded box, with a dot of its color before it. */
export function Pill({ tone, className, children, ...props }: PillProps) {
  const { base, dot } = pill({ tone });
  return (
    <span className={base({ className })} {...props}>
      <span aria-hidden="true" className={dot()} />
      {children}
    </span>
  );
}
