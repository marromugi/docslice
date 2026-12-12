/** Reports whether href is an absolute http, https or mailto URL. */
export function leavesForTheWeb(href: string): boolean {
  return /^(https?:\/\/|mailto:)/i.test(href);
}
