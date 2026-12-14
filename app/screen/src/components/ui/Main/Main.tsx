import { main } from "./style";
import type { MainProps } from "./type";

/** The page's one column. */
export function Main({ className, ...props }: MainProps) {
  return <main className={main({ className })} {...props} />;
}
