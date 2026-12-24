/** Brings an element into sight by scrolling the pane it is in and nothing around that, where the browser can: a page of
 * panes one above the other stays where the person is. */
export function bringInPane(element: Element | null | undefined, options: ScrollIntoViewOptions): void {
  const inPane: ScrollIntoViewOptions & { container: "nearest" } = { ...options, container: "nearest" };
  element?.scrollIntoView(inPane);
}
