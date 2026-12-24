import { shellWord } from "@/lib/documents/shellWord";

/** The line a person pastes into Claude Code to slice file into work: `/docslice:slice FILE WORK`. */
export function sliceCommand(file: string, work: string): string {
  return `/docslice:slice ${shellWord(file)} ${shellWord(work)}`;
}
