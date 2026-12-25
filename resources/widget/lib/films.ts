/*
 * showFilmLinks swaps a video that could not load for the link to it.
 */
export function showFilmLinks(root: HTMLElement | ShadowRoot): void {
  const swap = (event: Event) => {
    const film = event.target;
    if (film instanceof HTMLVideoElement && film.classList.contains("film")) {
      film.nextElementSibling?.removeAttribute("hidden");
      film.remove();
    }
  };
  root.addEventListener("error", swap, true);
}
