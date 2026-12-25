import { raw } from "widget-jsx/jsx-runtime";

import { Film } from "../components/film";

/*
 * playFilms puts a video in the place of each link to one that was drawn
 * before this chunk arrived, and the link back when a video cannot load.
 */
export function playFilms(root: HTMLElement | ShadowRoot): void {
  for (const link of root.querySelectorAll<HTMLAnchorElement>("a.embed")) {
    if (link.parentElement?.previousElementSibling?.classList.contains("film")) {
      continue;
    }
    const title = link.querySelector(".text > span")?.textContent ?? "";
    const film = Film({ url: link.href, title, link: raw(link.outerHTML) });
    if (film) {
      link.outerHTML = String(film);
    }
  }
  const swap = (event: Event) => {
    const film = event.target;
    if (film instanceof HTMLVideoElement && film.classList.contains("film")) {
      film.nextElementSibling?.removeAttribute("hidden");
      film.remove();
    }
  };
  root.addEventListener("error", swap, true);
}
