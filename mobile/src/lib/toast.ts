/*
 * One short message at a time, over whatever is on screen, with an undo
 * when what happened can be taken back.
 */
import { Store } from "./store";

export interface Toast {
  id: number;
  text: string;
  undo?: () => void;
}

let count = 0;

export const toast = new Store<Toast | null>(null);

export function showToast(text: string, undo?: () => void) {
  count += 1;
  toast.set({ id: count, text, undo });
}
