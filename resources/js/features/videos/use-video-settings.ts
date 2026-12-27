/*
 * The video settings as the teammate is changing them. Changes show in
 * the preview right away and are kept once they are saved, all together.
 * A sound file is kept the moment it is chosen, since uploading it is the
 * choice.
 */
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useBlocker } from "@tanstack/react-router";
import { useState } from "react";

import { toast } from "@/components/base/toast/toast";
import { refusal } from "@/features/ai/use-agent";
import { usePermission } from "@/features/settings/inboxes";
import { useAccount } from "@/features/settings/use-account";
import {
  updateVideoSettings,
  uploadVideoMusic,
  type VideoSettings,
  type VideoSettingsChange,
  videoSettingsKey,
  videoSettingsQuery,
} from "@/lib/api/videos";

/*
 * unsaved keeps the changes that differ from what is saved, so a value
 * put back is no change.
 */
export function unsaved(saved: VideoSettings, change: VideoSettingsChange): VideoSettingsChange {
  return Object.fromEntries(
    Object.entries(change).filter(
      ([field, value]) => JSON.stringify(value) !== JSON.stringify(saved[field as keyof VideoSettings]),
    ),
  );
}

/* Half-written pronunciations are left out of what is saved. */
function complete(change: VideoSettingsChange): VideoSettingsChange {
  if (!change.pronunciations) {
    return change;
  }
  const pronunciations = change.pronunciations
    .map(({ word, say }) => ({ word: word.trim(), say: say.trim() }))
    .filter(({ word, say }) => word !== "" && say !== "");

  return { ...change, pronunciations };
}

export function useVideoSettings() {
  const workspace = useAccount().workspace.id;
  const client = useQueryClient();
  const { data: view, isError } = useQuery({ ...videoSettingsQuery(workspace), enabled: workspace !== "" });
  const manage = usePermission(workspace, "ai_actions:manage");
  const [pending, setPending] = useState<VideoSettingsChange>({});
  /* Counts resets, to start the fields over that hold their own text. */
  const [round, setRound] = useState(0);
  const reset = () => {
    setPending({});
    setRound((count) => count + 1);
  };
  const save = useMutation({
    mutationFn: () => updateVideoSettings(workspace, complete(pending)),
    onSuccess: (saved) => {
      client.setQueryData(videoSettingsKey(workspace), saved);
      reset();
      toast.success("Videos saved");
    },
  });
  const upload = useMutation({
    mutationFn: (file: File) => uploadVideoMusic(workspace, file),
    onSuccess: (saved) => {
      client.setQueryData(videoSettingsKey(workspace), saved);
      setPending(({ music: _, ...rest }) => rest);
      toast.success("Your music is in", { description: "New videos play it quietly under the voice." });
    },
    onError: (error) =>
      toast.error("That file can't be used", { description: refusal(error, "Upload an MP3, M4A, WAV or OGG file.") }),
  });
  const dirty = Object.keys(pending).length > 0;
  useBlocker({
    shouldBlockFn: () => dirty && !window.confirm("Leave without saving your changes?"),
    enableBeforeUnload: () => dirty,
  });

  return {
    workspace,
    manage,
    view,
    isError,
    shown: view ? { ...view.data, ...pending } : undefined,
    round,
    dirty,
    save,
    upload,
    reset,
    /* Drops an unsaved choice, for one that is no longer there to choose. */
    forget: (field: keyof VideoSettingsChange) => setPending(({ [field]: _, ...rest }) => rest),
    change: (next: VideoSettingsChange) =>
      setPending((current) => (view ? unsaved(view.data, { ...current, ...next }) : current)),
  };
}

export type Held = ReturnType<typeof useVideoSettings>;
