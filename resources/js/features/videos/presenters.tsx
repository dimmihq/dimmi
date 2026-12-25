/*
 * Who presents the videos: nobody, a person who comes with dimmi, or one
 * the workspace had drawn. A ready-made presenter brings the voice that
 * suits them, which can be changed below. A drawing goes on when the page
 * closes, so its card shows where it is.
 */
import { RiAddLine, RiDeleteBinLine, RiErrorWarningLine, RiUserForbidLine } from "@remixicon/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { Radio as AriaRadio } from "react-aria-components";

import { IconButton } from "@/components/base/buttons/icon-button";
import { AlertDialog } from "@/components/base/modal/modal";
import { Radio, RadioGroup } from "@/components/base/radio/radio";
import { SegmentedControl, SegmentedControlItem } from "@/components/base/segmented-control/segmented-control";
import { SpinnerGlyph } from "@/components/base/spinner/spinner";
import { toast } from "@/components/base/toast/toast";
import { refusal } from "@/features/ai/use-agent";
import { Row, Section } from "@/features/settings/layout";
import {
  deleteVideoPresenter,
  type VideoPresenter,
  videoPresentersKey,
  videoPresentersQuery,
  videoSettingsKey,
} from "@/lib/api/videos";
import { cx } from "@/utils/cx";

import { Notice, type Part } from "./parts";
import { PresenterDialog } from "./presenter-dialog";
import { PresenterPicture } from "./presenter-picture";
import type { Held } from "./use-video-settings";

const NOBODY = "nobody";

const frame =
  "relative flex aspect-[4/3] w-full items-center justify-center overflow-hidden rounded-xl bg-background-secondary-default ring-1 ring-border-button-default";

function Choice({ value, name, children }: { value: string; name: string; children: ReactNode }) {
  return (
    <AriaRadio
      value={value}
      aria-label={name}
      className="group flex w-full cursor-pointer flex-col gap-1.5 outline-none data-[disabled]:cursor-not-allowed"
    >
      <span
        className={cx(
          frame,
          "transition-shadow group-data-[selected]:ring-2 group-data-[selected]:ring-border-focus-ring group-data-[selected]:ring-offset-2",
          "group-data-[focus-visible]:ring-2 group-data-[focus-visible]:ring-border-focus-ring group-data-[focus-visible]:ring-offset-2",
        )}
      >
        {children}
      </span>
      <span className="truncate px-0.5 text-body-2-regular text-text-secondary group-data-[selected]:text-text-primary">
        {name}
      </span>
    </AriaRadio>
  );
}

/* A card that opens the dialog: to make a presenter, or to go on with one. */
function OpenCard({ label, onOpen, children }: { label: string; onOpen: () => void; children: ReactNode }) {
  return (
    <button
      type="button"
      onClick={onOpen}
      className="group flex w-full cursor-pointer flex-col gap-1.5 text-start outline-none"
    >
      <span
        className={cx(
          frame,
          "text-foreground-icon-secondary transition-colors group-hover:bg-background-tertiary-default",
          "group-focus-visible:ring-2 group-focus-visible:ring-border-focus-ring",
        )}
      >
        {children}
      </span>
      <span className="truncate px-0.5 text-body-2-regular text-text-secondary">{label}</span>
    </button>
  );
}

function Unfinished({
  presenter,
  workspace,
  onOpen,
}: {
  presenter: VideoPresenter;
  workspace: string;
  onOpen: () => void;
}) {
  switch (presenter.status) {
    case "drawing":
      return (
        <OpenCard label="Drawing…" onOpen={onOpen}>
          <SpinnerGlyph size="md" />
        </OpenCard>
      );
    case "failed":
      return (
        <OpenCard label="Couldn't be drawn" onOpen={onOpen}>
          <RiErrorWarningLine aria-hidden className="size-6" />
        </OpenCard>
      );
    default:
      return (
        <OpenCard label="Choose a picture" onOpen={onOpen}>
          <span className="grid size-full grid-cols-2">
            {Array.from({ length: presenter.pictures }, (_, picture) => (
              <PresenterPicture
                // biome-ignore lint/suspicious/noArrayIndexKey: a picture is known by its number.
                key={picture}
                workspace={workspace}
                presenter={presenter.id}
                picture={picture}
              />
            ))}
          </span>
        </OpenCard>
      );
  }
}

/* One of the workspace's own, with a way to delete it. */
function Own({
  presenter,
  workspace,
  onDelete,
}: {
  presenter: VideoPresenter;
  workspace: string;
  onDelete?: () => void;
}) {
  return (
    <div className="relative">
      <Choice value={presenter.id} name={presenter.name}>
        <PresenterPicture workspace={workspace} presenter={presenter.id} picture={presenter.picture ?? 0} />
      </Choice>
      {onDelete ? (
        <IconButton
          aria-label={`Delete ${presenter.name}`}
          size="small"
          icon={RiDeleteBinLine}
          onClick={onDelete}
          className="absolute end-1.5 top-1.5"
        />
      ) : null}
    </div>
  );
}

export function PresenterSection({
  settings,
  options,
  disabled,
  onChange,
  available,
  held: { workspace, forget },
}: Part & { available: boolean; held: Held }) {
  const client = useQueryClient();
  const { data: own = [] } = useQuery({ ...videoPresentersQuery(workspace), enabled: available });
  /* The presenter the dialog is about, new for one still to be described. */
  const [open, setOpen] = useState<string | null>(null);
  const [deleting, setDeleting] = useState<VideoPresenter | null>(null);
  const remove = useMutation({
    mutationFn: (id: string) => deleteVideoPresenter(workspace, id),
    onSuccess: async (_, id) => {
      setOpen(null);
      await client.invalidateQueries({ queryKey: videoPresentersKey(workspace) });
      if (settings.presenter === id) {
        forget("presenter");
        await client.invalidateQueries({ queryKey: videoSettingsKey(workspace) });
      }
    },
    onError: (error) => toast.error("That presenter is still here", { description: refusal(error, "Try again.") }),
  });

  if (!available) {
    return (
      <Section title="Presenter" bare>
        <Notice>
          A presenter can host your videos on camera. That needs a key for pictures and one for video clips, which an
          admin adds under AI providers. One OpenRouter key covers both.
        </Notice>
      </Section>
    );
  }

  const pick = (key: string) => {
    if (key === NOBODY) {
      onChange({ presenter: "" });
      return;
    }
    const ready = options.presenters.find((each) => each.key === key);
    onChange(ready ? { presenter: key, voice: ready.voice } : { presenter: key });
  };

  return (
    <Section
      title="Presenter"
      description="Tells the story of your videos on camera, in different clothes each time. All of them are generated by AI."
      bare
    >
      <div className="flex flex-col gap-4 pt-1">
        <RadioGroup
          aria-label="Presenter"
          isDisabled={disabled}
          value={settings.presenter || NOBODY}
          onChange={pick}
          orientation="horizontal"
          className="grid grid-cols-2 gap-3 sm:grid-cols-4"
        >
          <Choice value={NOBODY} name="Nobody">
            <RiUserForbidLine aria-hidden className="size-6 text-foreground-icon-secondary" />
          </Choice>
          {options.presenters.map((each) => (
            <Choice key={each.key} value={each.key} name={each.name}>
              <PresenterPicture workspace={workspace} presenter={each.key} picture={0} />
            </Choice>
          ))}
          {own.map((each) =>
            each.status === "ready" ? (
              <Own
                key={each.id}
                presenter={each}
                workspace={workspace}
                onDelete={disabled ? undefined : () => setDeleting(each)}
              />
            ) : disabled ? null : (
              <Unfinished key={each.id} presenter={each} workspace={workspace} onOpen={() => setOpen(each.id)} />
            ),
          )}
          {disabled ? null : (
            <OpenCard label="Make your own" onOpen={() => setOpen("new")}>
              <RiAddLine aria-hidden className="size-6" />
            </OpenCard>
          )}
        </RadioGroup>
        {settings.presenter === "" ? null : (
          <div className="flex flex-col rounded-2xl bg-background-secondary-default ps-3">
            <div className="flex flex-col gap-3 border-separator-border border-b py-3 pe-3">
              <span className="text-body-regular text-text-primary">How they appear</span>
              <RadioGroup
                aria-label="How they appear"
                isDisabled={disabled}
                value={settings.presenter_style}
                onChange={(style) => onChange({ presenter_style: style })}
              >
                {options.presenter_styles.map((style) => (
                  <Radio key={style.key} value={style.key} size="sm">
                    <span className="flex min-w-0 flex-col">
                      <span className="text-body-regular text-text-primary">{style.name}</span>
                      <span className="text-body-2-regular text-text-secondary">{style.about}</span>
                    </span>
                  </Radio>
                ))}
              </RadioGroup>
            </div>
            <Row label="Where they are" description="The room behind the presenter.">
              <SegmentedControl
                aria-label="Where they are"
                isDisabled={disabled}
                selectedKeys={[settings.presenter_place]}
                onSelectionChange={(keys) => {
                  const [place] = [...keys];
                  if (place) {
                    onChange({ presenter_place: String(place) });
                  }
                }}
              >
                {options.presenter_places.map((place) => (
                  <SegmentedControlItem key={place.key} id={place.key}>
                    {place.name}
                  </SegmentedControlItem>
                ))}
              </SegmentedControl>
            </Row>
          </div>
        )}
      </div>
      {open === null ? null : (
        <PresenterDialog
          workspace={workspace}
          presenter={own.find((each) => each.id === open)}
          onDrawing={(id) => setOpen(id)}
          onChosen={(id) => {
            setOpen(null);
            onChange({ presenter: id });
          }}
          onDiscard={(id) => remove.mutate(id)}
          discarding={remove.isPending}
          onClose={() => setOpen(null)}
        />
      )}
      <AlertDialog
        isOpen={deleting !== null}
        onOpenChange={(shown) => (shown ? undefined : setDeleting(null))}
        title={deleting ? `Delete ${deleting.name}?` : "Delete presenter?"}
        description="Videos they are in stay as they are. New videos won't have them."
        confirmLabel="Delete presenter"
        onConfirm={async () => {
          if (deleting) {
            await remove.mutateAsync(deleting.id);
          }
        }}
      />
    </Section>
  );
}
