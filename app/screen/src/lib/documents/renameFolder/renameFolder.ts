import { isRecord } from "@/lib/documents/isRecord";
import { type Written, writeJson } from "@/lib/documents/writeJson";

/** Files every document in folder from in folder to instead, and gives how many moved. */
export function renameFolder(from: string, to: string): Promise<Written<number>> {
  return writeJson("api/folders/rename", "POST", { from, to }, (answer) =>
    isRecord(answer) && typeof answer.moved === "number" && Number.isSafeInteger(answer.moved) ? answer.moved : undefined,
  );
}
