/*
 * What the sections of the videos page share: the settings they change,
 * and the note that says what is missing.
 */
import { RiInformationLine } from "@remixicon/react";
import type { ReactNode } from "react";

import type { VideoSettings, VideoSettingsChange, VideoSettingsView } from "@/lib/api/videos";

export interface Part {
  settings: VideoSettings;
  options: VideoSettingsView["options"];
  disabled: boolean;
  onChange: (change: VideoSettingsChange) => void;
}

export function Notice({ children }: { children: ReactNode }) {
  return (
    <div
      role="note"
      className="flex items-start gap-3 rounded-2xl bg-background-secondary-default p-4 text-body-regular text-text-secondary"
    >
      <RiInformationLine aria-hidden className="mt-0.5 size-5 shrink-0 text-foreground-icon-secondary" />
      <p>{children}</p>
    </div>
  );
}
