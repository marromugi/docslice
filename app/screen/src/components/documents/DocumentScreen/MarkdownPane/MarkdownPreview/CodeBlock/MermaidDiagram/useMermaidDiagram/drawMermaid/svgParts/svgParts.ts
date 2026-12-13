/** Mermaid's drawing, made ready for a page whose Content-Security-Policy refuses inline styles: the <svg> moved into
 * `into`, its <style> elements taken out as `css`, and each style attribute set again through the element's style
 * object, which the policy allows. Scripts and on* attributes are dropped, and so are link targets (href, xlink:href):
 * strict mermaid keeps links from labels and `click` lines, and following one would leave the app. */
export function svgParts(markup: string, into: Document): { svg: SVGSVGElement; css: string } {
  const parsed = new DOMParser().parseFromString(markup, "text/html");
  const svg = parsed.body.querySelector("svg");
  if (svg === null) throw new Error(`mermaid drew no <svg>: ${markup.slice(0, 200)}`);
  for (const script of svg.querySelectorAll("script")) script.remove();
  const css = [...svg.querySelectorAll("style")]
    .map((style) => {
      style.remove();
      return style.textContent;
    })
    .join("\n");
  const elements = [svg, ...svg.querySelectorAll<HTMLElement | SVGElement>("*")];
  for (const element of elements) {
    for (const { name } of [...element.attributes]) {
      const lower = name.toLowerCase();
      if (lower.startsWith("on") || lower === "href" || lower === "xlink:href") element.removeAttribute(name);
    }
  }
  const styled = elements.flatMap((element) => {
    const style = element.getAttribute("style");
    if (style === null) return [];
    element.removeAttribute("style");
    return [{ element, style }];
  });
  const adopted = into.adoptNode(svg);
  for (const { element, style } of styled) element.style.cssText = style;
  return { svg: adopted, css };
}
