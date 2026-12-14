import { expect, it } from "vitest";
import config from "./vite.config";

it("builds with relative URLs, so the page and its files load under /<token>/", () => {
  expect(config.base).toBe("./");
});
