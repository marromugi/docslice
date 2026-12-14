import { dropBox } from "./style";
import type { DropBoxProps } from "./type";

/** A dashed box to drop files on. */
export function DropBox({ tone, className, ...props }: DropBoxProps) {
  return <section className={dropBox({ tone, className })} {...props} />;
}
