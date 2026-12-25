/*
 * The videos page: how the narrated videos Operator makes for articles
 * sound and look. The preview at the top changes with every choice, and
 * each voice and track can be heard before it is picked. An install
 * without a recorder or a voice says so first.
 */
import { RiPlayFill, RiStopFill, RiUploadLine } from "@remixicon/react";
import { useRef } from "react";
import { Radio as AriaRadio } from "react-aria-components";

import { Button } from "@/components/base/buttons/button";
import { IconButton } from "@/components/base/buttons/icon-button";
import { Radio, RadioGroup } from "@/components/base/radio/radio";
import { SegmentedControl, SegmentedControlItem } from "@/components/base/segmented-control/segmented-control";
import { Select, SelectItem } from "@/components/base/select/select";
import { toast } from "@/components/base/toast/toast";
import { Colour } from "@/features/settings/controls";
import { PageSkeleton, Row, Section, SettingsPage } from "@/features/settings/layout";
import { SaveBar } from "@/features/settings/save-bar";
import { failureText } from "@/features/settings/teams";
import {
  MAX_MUSIC_BYTES,
  OWN_MUSIC,
  type VideoBackdrop,
  type VideoCaptions,
  type VideoChoice,
  type VideoSettings,
  type VideoSettingsView,
  videoMusic,
  voiceSample,
} from "@/lib/api/videos";
import { cx } from "@/utils/cx";

import { backdropNames, captionNames, lookOf } from "./look";
import { Notice, type Part } from "./parts";
import { PresenterSection } from "./presenters";
import { Pronunciations } from "./pronunciations";
import { Remembered } from "./remembered";
import { useSound } from "./use-sound";
import { type Held, useVideoSettings } from "./use-video-settings";
import { VideoPreview } from "./video-preview";

type Sound = ReturnType<typeof useSound>;

/*
 * Listenable is a choice in a list that can be heard before it is picked.
 */
function Listenable({
  id,
  name,
  about,
  playing,
  onPlay,
}: {
  id: string;
  name: string;
  about?: string;
  playing: boolean;
  onPlay?: () => void;
}) {
  return (
    <div className="flex min-h-12 items-center gap-2 border-separator-border border-b pe-2 last:border-b-0">
      <Radio value={id} size="sm" className="min-w-0 flex-1 py-3">
        <span className="flex min-w-0 flex-col">
          <span className="truncate text-body-regular text-text-primary">{name}</span>
          {about ? <span className="text-body-2-regular text-text-secondary">{about}</span> : null}
        </span>
      </Radio>
      {onPlay ? (
        <IconButton
          aria-label={playing ? `Stop ${name}` : `Listen to ${name}`}
          variant="quiet"
          size="small"
          icon={playing ? RiStopFill : RiPlayFill}
          onClick={onPlay}
        />
      ) : null}
    </div>
  );
}

function Voice({
  settings,
  options,
  disabled,
  onChange,
  sound,
  workspace,
}: Part & { sound: Sound; workspace: string }) {
  const { language } = settings;
  const spoken = options.languages.find((each) => each.key === language);

  return (
    <Section
      title="Voice"
      action={
        <Select
          aria-label="Language"
          size="sm"
          isDisabled={disabled}
          selectedKey={language}
          onSelectionChange={(key) => {
            sound.stop();
            onChange({ language: String(key) });
          }}
          popoverClassName="w-64"
        >
          {options.languages.map((each) => (
            <SelectItem key={each.key} id={each.key} textValue={each.name}>
              <span className="flex min-w-0 items-baseline gap-2">
                {each.name}
                {each.about === each.name ? null : (
                  <span className="truncate text-body-2-regular text-text-tertiary">{each.about}</span>
                )}
              </span>
            </SelectItem>
          ))}
        </Select>
      }
      description={
        language === "en"
          ? "Reads the narration, and speaks for the presenter. Every voice speaks every language."
          : `Narration and captions are written in ${spoken?.about ?? "this language"}. What is on screen stays as your product shows it.`
      }
    >
      <RadioGroup
        aria-label="Voice"
        isDisabled={disabled}
        value={settings.voice}
        onChange={(voice) => onChange({ voice })}
        className="gap-0"
      >
        {options.voices.map((voice) => (
          <Listenable
            key={voice.key}
            id={voice.key}
            name={voice.name}
            about={voice.about}
            playing={sound.playing === `voice:${voice.key}`}
            onPlay={() => sound.toggle(`voice:${voice.key}`, () => voiceSample(workspace, voice.key, language))}
          />
        ))}
      </RadioGroup>
    </Section>
  );
}

function Backdrops({ settings, options, disabled, onChange }: Part) {
  return (
    <RadioGroup
      aria-label="Background"
      isDisabled={disabled}
      value={settings.backdrop}
      onChange={(backdrop) => onChange({ backdrop: backdrop as VideoBackdrop })}
      orientation="horizontal"
      className="grid grid-cols-3 gap-3 sm:grid-cols-6"
    >
      {options.backdrops.map((backdrop) => {
        const look = lookOf(backdrop, "off", settings.accent);

        return (
          <AriaRadio
            key={backdrop}
            value={backdrop}
            className="group flex cursor-pointer flex-col items-center gap-1.5 outline-none data-[disabled]:cursor-not-allowed"
          >
            <span
              aria-hidden
              className={cx(
                "relative block aspect-video w-full overflow-hidden rounded-lg ring-1 ring-border-button-default transition-shadow",
                "group-data-[selected]:ring-2 group-data-[selected]:ring-border-focus-ring group-data-[selected]:ring-offset-2",
                "group-data-[focus-visible]:ring-2 group-data-[focus-visible]:ring-border-focus-ring group-data-[focus-visible]:ring-offset-2",
              )}
              style={{ background: look.panel.round ? look.background : "#fff" }}
            >
              <span
                className={cx(
                  "absolute bg-white",
                  look.panel.round ? "inset-x-[14%] inset-y-[16%] rounded-sm shadow-sm" : "inset-0",
                )}
              />
            </span>
            <span className="text-body-2-regular text-text-secondary group-data-[selected]:text-text-primary">
              {backdropNames[backdrop]}
            </span>
          </AriaRadio>
        );
      })}
    </RadioGroup>
  );
}

function LookSection({ settings, options, disabled, onChange, round }: Part & { round: number }) {
  const caption = options.languages.find((each) => each.key === settings.language)?.sample ?? "";
  /* The set of a presenter at a desk is in the theme color, and so is what is around the product. */
  const themed = settings.presenter !== "" && settings.presenter_style === "desk" && settings.backdrop === "soft";

  return (
    <Section title="Look" bare>
      <div className="flex flex-col gap-4">
        <VideoPreview
          backdrop={themed ? "brand" : settings.backdrop}
          captions={settings.captions}
          accent={settings.accent}
          caption={caption}
          language={settings.language}
        />
        <Backdrops settings={settings} options={options} disabled={disabled} onChange={onChange} />
        {themed ? (
          <p className="ps-3 text-body-2-regular text-text-tertiary">
            With a presenter at a desk, Soft becomes your theme color.
          </p>
        ) : null}
        <div className="flex flex-col rounded-2xl bg-background-secondary-default ps-3">
          <Row label="Captions" description="Readers can also turn on captions in the player.">
            <SegmentedControl
              aria-label="Captions"
              isDisabled={disabled}
              selectedKeys={[settings.captions]}
              onSelectionChange={(keys) => {
                const [captions] = [...keys];
                if (captions) {
                  onChange({ captions: captions as VideoCaptions });
                }
              }}
            >
              {options.captions.map((place) => (
                <SegmentedControlItem key={place} id={place}>
                  {captionNames[place]}
                </SegmentedControlItem>
              ))}
            </SegmentedControl>
          </Row>
          <Row label="Theme color" description="Colors the highlights and the wall behind a presenter at a desk.">
            <Colour
              key={round}
              label="Theme color"
              value={settings.accent}
              disabled={disabled}
              onChange={(accent) => onChange({ accent })}
            />
          </Row>
        </div>
      </div>
    </Section>
  );
}

function UploadMusic({ has, pending, onPick }: { has: boolean; pending: boolean; onPick: (file: File) => void }) {
  const input = useRef<HTMLInputElement>(null);

  return (
    <>
      <input
        ref={input}
        type="file"
        aria-label="Music file"
        accept="audio/*,.mp3,.m4a,.wav,.ogg"
        hidden
        onChange={(event) => {
          const file = event.currentTarget.files?.[0];
          event.currentTarget.value = "";
          if (!file) {
            return;
          }
          if (file.size > MAX_MUSIC_BYTES) {
            toast.error("That file is too large", { description: "Music can be up to 15 MB." });
            return;
          }
          onPick(file);
        }}
      />
      <Button
        variant="secondary"
        size="xs"
        leadingIcon={RiUploadLine}
        loading={pending}
        onClick={() => input.current?.click()}
      >
        {has ? "Replace yours" : "Upload yours"}
      </Button>
    </>
  );
}

const NO_MUSIC = "none";

function Music({ settings, options, disabled, onChange, sound, held }: Part & { sound: Sound; held: Held }) {
  const own: VideoChoice[] = settings.music_name
    ? [{ key: OWN_MUSIC, name: settings.music_name, about: "Your own file" }]
    : [];

  return (
    <Section
      title="Background music"
      description="Plays quietly and gets quieter while the voice speaks."
      action={
        disabled ? undefined : (
          <UploadMusic
            has={own.length > 0}
            pending={held.upload.isPending}
            onPick={(file) => {
              sound.stop();
              held.upload.mutate(file);
            }}
          />
        )
      }
    >
      <RadioGroup
        aria-label="Background music"
        isDisabled={disabled}
        value={settings.music || NO_MUSIC}
        onChange={(music) => onChange({ music: music === NO_MUSIC ? "" : music })}
        className="gap-0"
      >
        <Listenable id={NO_MUSIC} name="No music" playing={false} />
        {[...own, ...options.tracks].map((track) => (
          <Listenable
            key={track.key}
            id={track.key}
            name={track.name}
            about={track.about}
            playing={sound.playing === `music:${track.key}`}
            onPlay={() => sound.toggle(`music:${track.key}`, () => videoMusic(held.workspace, track.key))}
          />
        ))}
      </RadioGroup>
    </Section>
  );
}

function Sections({ held, view, settings }: { held: Held; view: VideoSettingsView; settings: VideoSettings }) {
  const sound = useSound();
  const part = { settings, options: view.options, disabled: !held.manage, onChange: held.change };

  return (
    <>
      {view.videos_available ? null : (
        <Notice>
          Videos need two things first: a recorder on this server, and a Fish Audio or OpenRouter key under AI
          providers. You can choose how videos will look and sound now.
        </Notice>
      )}
      <PresenterSection {...part} available={view.presenters_available} held={held} />
      <LookSection {...part} round={held.round} />
      <Voice {...part} sound={sound} workspace={held.workspace} />
      <Music {...part} sound={sound} held={held} />
      <Pronunciations
        key={held.round}
        words={settings.pronunciations}
        disabled={!held.manage}
        onChange={(pronunciations) => held.change({ pronunciations })}
      />
      <Remembered options={view.options} workspace={held.workspace} />
    </>
  );
}

export function VideosSettings() {
  const held = useVideoSettings();
  if (!held.view || !held.shown) {
    return held.isError ? (
      <SettingsPage title="Videos">
        <Notice>These settings didn't load. Refresh the page to try again.</Notice>
      </SettingsPage>
    ) : (
      <PageSkeleton />
    );
  }

  return (
    <SettingsPage
      title="Videos"
      description="Ask Operator for an article with a video. It uses your product in a real browser, records every step and narrates it."
      footer={
        <SaveBar
          dirty={held.dirty}
          saving={held.save.isPending}
          error={held.save.error ? failureText(held.save.error) : null}
          onSave={() => held.save.mutate()}
          onDiscard={held.reset}
        />
      }
    >
      <Sections held={held} view={held.view} settings={held.shown} />
    </SettingsPage>
  );
}
