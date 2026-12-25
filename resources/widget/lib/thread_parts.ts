/*
 * What the thread chunk carries: the components that draw a conversation
 * and the videos of articles, and the stylesheet of its bubbles, action
 * cards and videos, adopted once into each messenger root that shows one.
 */
import actions from "../styles/actions.css?inline";
import bubbles from "../styles/bubbles.css?inline";
import films from "../styles/films.css?inline";
import { showFilmLinks } from "./films";

export { Film } from "../components/film";
export { ActionBlock, Delivery, Said, Thread, Typing } from "../components/thread";

const styled = new WeakSet<ShadowRoot>();

export function adopt(root: ShadowRoot) {
  if (styled.has(root)) {
    return;
  }
  const sheet = new CSSStyleSheet();
  sheet.replaceSync(bubbles + actions + films);
  root.adoptedStyleSheets = [...root.adoptedStyleSheets, sheet];
  styled.add(root);
  showFilmLinks(root);
}
