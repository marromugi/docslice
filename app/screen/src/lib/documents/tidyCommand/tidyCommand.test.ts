import { expect, it } from "vitest";
import { makeCommand, tidyCommand } from "./tidyCommand";

it("names the folder or WORK, and what is asked of this time when anything is", () => {
  expect(tidyCommand("/d/work", " ")).toBe("/docslice:tidy /d/work");
  expect(tidyCommand("帳票 A", " 表だけ見て ")).toBe("/docslice:tidy '帳票 A' '表だけ見て'");
  expect(makeCommand(3)).toBe("/docslice:tidy --id 3");
});
