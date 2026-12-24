import { shellWord } from "@/lib/documents/shellWord";

/** The line a person pastes into Claude Code to have the documents of a folder, or the one with that WORK folder,
 * looked over for what to tidy. wish is what they ask of this time alone; empty for nothing. */
export function tidyCommand(target: string, wish: string): string {
  const said = wish.trim();
  return `/docslice:tidy ${shellWord(target)}${said === "" ? "" : ` ${shellWord(said)}`}`;
}

/** The line that has what was answered on the screen made. */
export function makeCommand(id: number): string {
  return `/docslice:tidy --id ${String(id)}`;
}
