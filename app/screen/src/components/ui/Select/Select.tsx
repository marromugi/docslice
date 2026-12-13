import { select } from "./style";
import type { SelectProps } from "./type";

/** A list to pick one value from. */
export function Select({ className, ...props }: SelectProps) {
  return <select className={select({ className })} {...props} />;
}
