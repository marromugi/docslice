import { textArea } from "./style";
import type { TextAreaProps } from "./type";

/** A box to write a few lines in. */
export function TextArea({ className, ...props }: TextAreaProps) {
  return <textarea className={textArea({ className })} {...props} />;
}
