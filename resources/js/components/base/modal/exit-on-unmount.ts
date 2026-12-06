"use client";

import { useCallback, useLayoutEffect, useRef } from "react";

/**
 * useExitOnUnmount — plays an overlay's close animation even when its
 * parent removes it while it is still open.
 *
 * Most dialogs in the app are rendered only while they are needed:
 *
 *   {editing ? <RoomSettingsModal room={editing} onClose={() => setEditing(null)} /> : null}
 *
 * with `isOpen` always true. Closing them unmounts the overlay in the same
 * render, so React Aria never sees `isOpen` turn false and never plays the
 * exit transition. Rather than rewrite every caller, the overlay itself
 * keeps a copy of its last frame: when it unmounts while still on screen, a
 * static clone takes its place, takes the `data-exiting` state the styles
 * already animate, and is removed once its transitions finish. The
 * removed overlay keeps its classes and field values, so the clone is
 * made from it after React takes it off the page. The clone lets clicks
 * through, so the page is usable at once.
 *
 * An overlay closed through `isOpen` plays its own exit first and is gone
 * from the page by the time it unmounts, so nothing is cloned for it.
 *
 * Returns the ref to put on the overlay element (ModalOverlay).
 */
export function useExitOnUnmount<T extends HTMLElement>() {
  const node = useRef<T | null>(null);

  const ref = useCallback((element: T | null) => {
    if (element) node.current = element;
  }, []);

  useLayoutEffect(
    () => () => {
      const overlay = node.current;
      const parent = overlay?.parentNode;
      if (!overlay || !parent || overlay.hasAttribute("data-exiting")) return;

      // Decide once the commit is done: an overlay React really removed is
      // gone from the page by then, one StrictMode only re-ran the effects
      // of is still there and needs nothing.
      queueMicrotask(() => {
        if (!overlay.isConnected) playExit(overlay, parent);
      });
    },
    [],
  );

  return ref;
}

/** The longest a clone stays, should its transitions never report done. */
const maxExitMs = 1000;

function playExit(overlay: HTMLElement, parent: ParentNode) {
  const ghost = overlay.cloneNode(true) as HTMLElement;
  keepFieldValues(overlay, ghost);
  // Like React Aria's own exit, the closing dialog stays in the page,
  // role and all, until it is gone; only clicks pass through it.
  ghost.style.pointerEvents = "none";

  parent.appendChild(ghost);

  // Settle the clone in its open state before it starts leaving, so the
  // change of state below is a transition and not a jump.
  ghost.getBoundingClientRect();

  const animated = [ghost, ...ghost.querySelectorAll<HTMLElement>("[data-entering], [class*='data-[exiting]']")];
  for (const element of animated) {
    element.removeAttribute("data-entering");
    element.setAttribute("data-exiting", "true");
  }

  let removed = false;
  const remove = () => {
    if (removed) return;
    removed = true;
    ghost.remove();
  };

  // Browsers without the Web Animations API, such as jsdom, get no exit.
  const transitions = typeof ghost.getAnimations === "function" ? ghost.getAnimations({ subtree: true }) : [];
  if (transitions.length === 0) {
    remove();
    return;
  }

  Promise.allSettled(transitions.map((transition) => transition.finished)).then(remove);
  window.setTimeout(remove, maxExitMs);
}

/**
 * keepFieldValues copies what was typed into the fields, which a clone
 * leaves behind: it copies attributes, not the fields' live values.
 */
function keepFieldValues(from: HTMLElement, to: HTMLElement) {
  const source = from.querySelectorAll<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>("input, textarea, select");
  const target = to.querySelectorAll<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>("input, textarea, select");

  source.forEach((field, index) => {
    const copy = target[index];
    if (!copy) return;
    if (field instanceof HTMLInputElement && copy instanceof HTMLInputElement) {
      copy.checked = field.checked;
      if (field.type === "file") return;
    }
    if (field instanceof HTMLSelectElement && copy instanceof HTMLSelectElement) {
      copy.selectedIndex = field.selectedIndex;
      return;
    }
    copy.value = field.value;
  });
}
