/*
 * Icons only a call shows, kept out of the core that every page loads.
 */
import { Icon } from "./icons";

export function MusicIcon() {
  return (
    <Icon>
      <path d="M9 17.5V6l10-2v11.5M9 17.5a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0ZM19 15.5a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0Z" />
    </Icon>
  );
}

export function MusicOffIcon() {
  return (
    <Icon>
      <path d="M9 17.5V9M11 5.6l8-1.6v11M9 17.5a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0ZM4 4l16 16" />
    </Icon>
  );
}
