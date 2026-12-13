// @vitest-environment jsdom
import { expect, it } from "vitest";
import { svgParts } from "./svgParts";

const drawn =
  '<svg id="d1" style="max-width: 300px;" onload="z()"><style>#d1 .node{fill:#eee}</style><g class="node" style="opacity: 0.5"><rect onclick="x()"></rect><script>window.ran = 1</script></g>' +
  '<a xlink:href="page2.md"><text>c</text></a>' +
  '<foreignObject><div xmlns="http://www.w3.org/1999/xhtml" style="display: table"><span onmouseover="y()"><a href="other.md">label</a></span></div></foreignObject></svg>';

it("takes the <style> out as css, and moves the <svg> into the given document", () => {
  const { svg, css } = svgParts(drawn, document);
  expect(css).toBe("#d1 .node{fill:#eee}");
  expect(svg.querySelector("style")).toBeNull();
  expect(svg.ownerDocument).toBe(document);
});

it("sets each style attribute again through the element's style", () => {
  const { svg } = svgParts(drawn, document);
  expect(svg.style.maxWidth).toBe("300px");
  expect(svg.querySelector<SVGGElement>("g")?.style.opacity).toBe("0.5");
  expect(svg.querySelector("div")?.style.display).toBe("table");
});

it("drops scripts, on* attributes and link targets, the <svg>'s own included", () => {
  const { svg } = svgParts(drawn, document);
  expect(svg.querySelector("script")).toBeNull();
  const dropped = [svg, ...svg.querySelectorAll("*")].flatMap((element) =>
    [...element.attributes].filter(({ name }) => name.startsWith("on") || name === "href" || name === "xlink:href").map(({ name }) => name),
  );
  expect(dropped).toEqual([]);
  expect(svg.querySelectorAll("a")).toHaveLength(2);
});

it("throws when mermaid drew no <svg>", () => {
  expect(() => svgParts("<p>nothing</p>", document)).toThrow("mermaid drew no <svg>");
});
