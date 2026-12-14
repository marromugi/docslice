// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";

const render = vi.hoisted(() => vi.fn<(id: string, source: string) => Promise<{ svg: string }>>());
vi.mock("mermaid", () => ({ default: { initialize: vi.fn(), render } }));

const { drawMermaid } = await import("./drawMermaid");

afterEach(() => {
  render.mockReset();
});

it("gives the drawing its size from its viewBox", async () => {
  render.mockResolvedValue({ svg: '<svg viewBox="4 4 2054 1417" style="max-width: 2054px"><style>g{}</style></svg>' });
  const drawing = await drawMermaid("flowchart TD\n  a --> b\n");
  expect(drawing.ok && drawing.size).toEqual({ width: 2054, height: 1417 });
});

it("draws a diagram mermaid gives no viewBox, with no size", async () => {
  render.mockResolvedValue({ svg: '<svg style="max-width: 400px"></svg>' });
  const drawing = await drawMermaid("info\n");
  expect(drawing.ok && drawing.size).toBeNull();
});
