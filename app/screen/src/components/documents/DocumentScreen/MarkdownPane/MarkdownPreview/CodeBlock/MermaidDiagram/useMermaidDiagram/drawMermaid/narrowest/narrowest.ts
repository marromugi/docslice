/** The narrowest a diagram is shrunk to fit the pane; narrower panes scroll it sideways, so its words stay readable. */
const narrowestWidth = "40rem";

/** The min-width for a diagram whose max-width mermaid set to its own width: a diagram narrower than
 * `narrowestWidth` keeps its own. */
export function narrowest(maxWidth: string): string {
  return maxWidth === "" ? narrowestWidth : `min(${maxWidth}, ${narrowestWidth})`;
}
