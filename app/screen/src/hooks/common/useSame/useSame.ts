import { useState } from "react";

/** value, or the one of an earlier render that reads the same: for what is to be done again only when it changes. */
export function useSame<T>(value: T): T {
  const [held, setHeld] = useState({ value });
  if (JSON.stringify(held.value) === JSON.stringify(value)) return held.value;
  setHeld({ value });
  return value;
}
