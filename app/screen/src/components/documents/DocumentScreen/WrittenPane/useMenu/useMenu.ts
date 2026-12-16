import { createContext, useContext } from "react";

export type MenuOpener = {
  /** Opens the menu of a block at a point of the window, about words of a framed page when there are any. */
  openAt: (block: HTMLElement, x: number, y: number, words: string) => void;
};

export const MenuContext = createContext<MenuOpener>({ openAt: () => undefined });

/** Opens the menu a right click on the document opens, for a part of it that hears its clicks itself. */
export function useMenu(): MenuOpener {
  return useContext(MenuContext);
}
