import { expect, it } from "vitest";
import { reasonOf } from "./reasonOf";

it("gives the first line of the error, without its closing colon", () => {
  expect(reasonOf(new Error("Parse error on line 2:\n...B[[[\n-------^\nExpecting 'SQE', got 'EOF'"))).toBe("Parse error on line 2");
});

it("reads a thrown value that isn't an Error", () => {
  expect(reasonOf("No diagram type detected")).toBe("No diagram type detected");
});

it("says mermaid gave no reason for an empty message", () => {
  expect(reasonOf(new Error(""))).toBe("mermaid gave no reason");
});
