/*
 * openPicker shows a sheet of choices and calls back with the one picked.
 * The choices are functions and pictures as well as words, so they are
 * held here rather than in the route's address.
 */
import { router } from "expo-router";
import type { ReactNode } from "react";

import { Store } from "./store";

export interface Choice {
  key: string;
  label: string;
  detail?: string;
  mark?: ReactNode;
  selected?: boolean;
}

export interface Picking {
  title: string;
  choices: Choice[];
  onPick: (key: string) => void;
}

export const picking = new Store<Picking | null>(null);

export function openPicker(next: Picking) {
  picking.set(next);
  router.push("/pick");
}
