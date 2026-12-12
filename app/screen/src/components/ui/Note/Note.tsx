import { note } from "./style";
import type { NoteProps } from "./type";

/** A paragraph of text beside the content: muted, or red for a failure. */
export function Note({ tone, className, ...props }: NoteProps) {
  return <p className={note({ tone, className })} {...props} />;
}
