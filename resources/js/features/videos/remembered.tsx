/*
 * What Operator remembers about how a kind of video should be. It is said
 * in a chat, so nothing is added here: what is kept can be seen, put in
 * other words and forgotten.
 */
import { RiDeleteBinLine, RiPencilLine } from "@remixicon/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { IconButton } from "@/components/base/buttons/icon-button";
import { AlertDialog } from "@/components/base/modal/modal";
import { Textarea } from "@/components/base/textarea/textarea";
import { toast } from "@/components/base/toast/toast";
import { refusal } from "@/features/ai/use-agent";
import { usePermission } from "@/features/settings/inboxes";
import { Section } from "@/features/settings/layout";
import {
  forgetVideoPreference,
  OWN_MUSIC,
  rewordVideoPreference,
  type VideoPreference,
  type VideoSettingsView,
  videoPreferencesQuery,
} from "@/lib/api/videos";

import { backdropNames, captionNames, captionSizeNames } from "./look";

type Options = VideoSettingsView["options"];

const kindNames: Record<VideoPreference["kind"], string> = {
  every: "All videos",
  guide: "Guides",
  launch: "Launch videos",
  walkthrough: "Walkthroughs",
  explainer: "Explainers",
  comparison: "Comparisons",
  overview: "Overviews",
  teaser: "Teasers",
};

function named(from: { key: string; name: string }[], key: string): string {
  return from.find((each) => each.key === key)?.name ?? key;
}

function captionLooks(kept: VideoPreference, options: Options): string[] {
  return [
    kept.caption_font && `Caption font: ${named(options.caption_fonts, kept.caption_font)}`,
    kept.caption_size && `Caption size: ${captionSizeNames[kept.caption_size]}`,
    kept.caption_color && `Caption text: ${kept.caption_color}`,
    kept.caption_box && `Caption box: ${kept.caption_box}`,
  ];
}

/*
 * looks says in words what a kind of video has different from the
 * settings, such as "Sunset background".
 */
function looks(kept: VideoPreference, options: Options): string[] {
  const music = { none: "No music", [OWN_MUSIC]: "Your own music" }[kept.music] ?? named(options.tracks, kept.music);

  const nobody = kept.presenter === "none";

  return [
    nobody ? "No presenter" : kept.presenter && `Presenter: ${named(options.presenters, kept.presenter)}`,
    nobody ? "" : kept.presenter_style && `Presenter appears: ${named(options.presenter_styles, kept.presenter_style)}`,
    nobody ? "" : kept.presenter_place && `Room: ${named(options.presenter_places, kept.presenter_place)}`,
    kept.backdrop && `Background: ${backdropNames[kept.backdrop]}`,
    kept.voice && `Voice: ${named(options.voices, kept.voice)}`,
    kept.language && `Language: ${named(options.languages, kept.language)}`,
    kept.captions && `Captions: ${captionNames[kept.captions]}`,
    ...captionLooks(kept, options),
    kept.accent && `Theme color: ${kept.accent}`,
    kept.music && `Music: ${music}`,
  ].filter((each) => typeof each === "string" && each !== "");
}

function Kept({ kept, options, workspace }: { kept: VideoPreference; options: Options; workspace: string }) {
  const client = useQueryClient();
  const manage = usePermission(workspace, "articles:write");
  const [asked, setAsked] = useState(false);
  const [draft, setDraft] = useState<string | null>(null);
  const name = kindNames[kept.kind];
  const done = async () => {
    await client.invalidateQueries({ queryKey: videoPreferencesQuery(workspace).queryKey });
    setDraft(null);
  };
  const failed = (error: unknown) =>
    toast.error("That didn't save", { description: refusal(error, "Try again in a moment.") });
  const reword = useMutation({
    mutationFn: (wishes: string) => rewordVideoPreference(workspace, kept.kind, wishes),
    onSuccess: done,
    onError: failed,
  });
  const forget = useMutation({
    mutationFn: () => forgetVideoPreference(workspace, kept.kind),
    onSuccess: async () => {
      await done();
      toast.success(`${name} follow your settings again`);
    },
    onError: failed,
  });

  return (
    <div className="flex items-start gap-2 border-separator-border border-b py-3 pe-2 last:border-b-0">
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <span className="text-body-regular text-text-primary">{name}</span>
        {draft === null ? (
          <p className="whitespace-pre-line text-body-2-regular text-text-secondary">{kept.wishes}</p>
        ) : (
          <div className="flex flex-col gap-2 py-1">
            <Textarea
              aria-label={`How you want ${name.toLowerCase()}`}
              value={draft}
              onChange={setDraft}
              rows={3}
              autoResize
              maxLength={2000}
            />
            <div className="flex gap-2">
              <Button size="xs" loading={reword.isPending} onClick={() => reword.mutate(draft)}>
                Save
              </Button>
              <Button size="xs" variant="secondary" onClick={() => setDraft(null)}>
                Cancel
              </Button>
            </div>
          </div>
        )}
        {looks(kept, options).map((each) => (
          <span key={each} className="text-body-2-regular text-text-tertiary">
            {each}
          </span>
        ))}
      </div>
      {manage && draft === null ? (
        <>
          <IconButton
            aria-label={`Edit ${name.toLowerCase()}`}
            variant="quiet"
            size="small"
            icon={RiPencilLine}
            onClick={() => setDraft(kept.wishes)}
          />
          <IconButton
            aria-label={`Forget ${name.toLowerCase()}`}
            variant="quiet"
            size="small"
            icon={RiDeleteBinLine}
            onClick={() => setAsked(true)}
          />
          <AlertDialog
            isOpen={asked}
            onOpenChange={setAsked}
            title={`Forget how you like ${name.toLowerCase()}?`}
            description="New ones follow your settings again. Videos already made stay as they are."
            confirmLabel="Forget"
            pendingLabel="Forgetting…"
            onConfirm={() => forget.mutateAsync()}
          />
        </>
      ) : null}
    </div>
  );
}

export function Remembered({ options, workspace }: { options: Options; workspace: string }) {
  const { data: kept, isError } = useQuery({ ...videoPreferencesQuery(workspace), enabled: workspace !== "" });
  if (isError) {
    return null;
  }

  return (
    <Section
      title="What Operator remembers"
      description="Tell Operator how you like a kind of video, and it keeps to it the next time."
      loading={kept === undefined}
    >
      {kept?.length === 0 ? (
        <p className="py-3 pe-3 text-body-regular text-text-tertiary">
          Nothing yet. For example, tell it “launch videos should end with Try it today”.
        </p>
      ) : (
        kept?.map((each) => <Kept key={each.kind} kept={each} options={options} workspace={workspace} />)
      )}
    </Section>
  );
}
