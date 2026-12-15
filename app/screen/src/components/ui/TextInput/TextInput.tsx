import { textInput } from "./style";
import type { TextInputProps } from "./type";

/** A one-line text field. */
export function TextInput({ className, ...props }: TextInputProps) {
  return <input type="text" className={textInput({ className })} {...props} />;
}
