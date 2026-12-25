/*
 * A video dimmi made, playing inside the messenger. It comes with the
 * thread chunk; an article opened before that has arrived shows the link.
 */
import type { Html } from "widget-jsx/jsx-runtime";

/*
 * Film plays the video at an address, or is nothing when dimmi did not
 * make what is there. The page around the messenger may not allow
 * media from the help center: showFilmLinks then shows the link instead.
 */
export function Film({ url, title, link }: { url: string; title: string; link: Html }) {
  return /\/help-videos\/[\w-]+\.mp4$/.test(url) ? (
    <>
      <video
        className="film"
        src={url}
        poster={url.replace(/mp4$/, "jpg")}
        aria-label={title}
        crossOrigin="anonymous"
        controls
        playsInline
        preload="none"
      >
        <track kind="captions" src={url.replace(/mp4$/, "vtt")} label="CC" />
      </video>
      <div hidden>{link}</div>
    </>
  ) : undefined;
}
