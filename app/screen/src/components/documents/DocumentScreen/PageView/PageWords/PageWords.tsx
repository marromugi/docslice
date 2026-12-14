import { Button } from "@/components/ui/Button";
import { TextArea } from "@/components/ui/TextArea";
import type { PageWordsProps } from "./type";

/** What is written of the whole page, put in the draft with the button or Enter; Shift+Enter starts a line. */
export function PageWords({ words, disabled, onEnter }: PageWordsProps) {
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
        aria-label="Words about the whole page"
        rows={1}
        className="min-w-24 flex-1"
        placeholder="About the whole page, for example: these two are one"
        value={words.text}
        onFocus={onEnter}
        onChange={(event) => {
          words.write(event.target.value);
        }}
        onKeyDown={(event) => {
          if (event.key !== "Enter" || event.shiftKey || event.nativeEvent.isComposing) return;
          event.preventDefault();
          if (canAdd) words.add();
        }}
      />
      <Button type="submit" tone="outline" className="shrink-0 text-xs/4" aria-label={`${words.adds}: words about the whole page`} disabled={!canAdd}>
        {words.adds}
      </Button>
    </form>
  );
}
