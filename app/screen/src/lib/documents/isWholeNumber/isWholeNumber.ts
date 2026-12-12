/** Reports whether value is a whole number JavaScript holds exactly, from least up. */
export function isWholeNumber(value: unknown, least: number): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= least;
}
