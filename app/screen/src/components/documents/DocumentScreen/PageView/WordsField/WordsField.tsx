import { Button } from "@/components/ui/Button";
import { TextArea } from "@/components/ui/TextArea";
import type { WordsFieldProps } from "./type";

/** A field for what a person writes to improve of the page or of a box, put in the draft with the button or Enter;
 * Shift+Enter starts a line. */
export function WordsField({ name, placeholder, words, disabled, autoFocus, onFocus, onBlur, onEscape }: WordsFieldProps) {
  const canAdd = !disabled && words.canAdd;
  return (
    <form
      className="flex min-w-0 flex-1 items-center gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        if (canAdd) words.add();
      }}
    >
      <TextArea
        aria-label={name}
        rows={2}
        className="min-w-24 flex-1"
        placeholder={placeholder}
        value={words.text}
        autoFocus={autoFocus}
        onFocus={onFocus}
        onBlur={onBlur}
        onChange={(event) => {
          words.write(event.target.value);
        }}
        onKeyDown={(event) => {
          if (event.nativeEvent.isComposing) return;
          if (event.key === "Escape" && onEscape !== undefined) {
            event.preventDefault();
            onEscape();
            return;
          }
          if (event.key !== "Enter" || event.shiftKey) return;
          event.preventDefault();
          if (canAdd) words.add();
        }}
      />
      <Button type="submit" tone="outline" className="shrink-0 text-xs/4" aria-label={`${words.adds}: ${name}`} disabled={!canAdd}>
        {words.adds}
      </Button>
    </form>
  );
}
