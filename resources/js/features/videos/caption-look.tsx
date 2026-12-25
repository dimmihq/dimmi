/*
 * How captions look, so they fit a brand: where they go, the font, the
 * size and the colors. Colors are for words on the video. Below the
 * product they stand on the background, which decides their color.
 */
import { SegmentedControl, SegmentedControlItem } from "@/components/base/segmented-control/segmented-control";
import { Select, SelectItem } from "@/components/base/select/select";
import { Switch } from "@/components/base/switch/switch";
import { Colour } from "@/features/settings/controls";
import { Row } from "@/features/settings/layout";
import type {
  VideoCaptionSize,
  VideoCaptions,
  VideoSettings,
  VideoSettingsChange,
  VideoSettingsView,
} from "@/lib/api/videos";

import { captionNames, captionSizeNames, DEFAULT_CAPTION_BOX, fontFamily, lookOf, NO_CAPTION_BOX } from "./look";

interface Part {
  settings: VideoSettings;
  options: VideoSettingsView["options"];
  disabled: boolean;
  onChange: (change: VideoSettingsChange) => void;
}

function Place({ settings, options, disabled, onChange }: Part) {
  return (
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
  );
}

function Letters({ settings, options, disabled, onChange }: Part) {
  return (
    <>
      <Row label="Caption font" description="Letters it doesn't have are set in a matching one.">
        <Select
          aria-label="Caption font"
          size="sm"
          isDisabled={disabled}
          selectedKey={settings.caption_font}
          onSelectionChange={(key) => onChange({ caption_font: String(key) })}
        >
          {options.caption_fonts.map((font) => (
            <SelectItem key={font.key} id={font.key} textValue={font.name}>
              <span style={{ fontFamily: fontFamily(font.key) }}>{font.name}</span>
            </SelectItem>
          ))}
        </Select>
      </Row>
      <Row label="Caption size">
        <SegmentedControl
          aria-label="Caption size"
          isDisabled={disabled}
          selectedKeys={[settings.caption_size]}
          onSelectionChange={(keys) => {
            const [size] = [...keys];
            if (size) {
              onChange({ caption_size: size as VideoCaptionSize });
            }
          }}
        >
          {(["small", "medium", "large"] as const)
            .filter((size) => options.caption_sizes.includes(size))
            .map((size) => (
              <SegmentedControlItem key={size} id={size}>
                {captionSizeNames[size]}
              </SegmentedControlItem>
            ))}
        </SegmentedControl>
      </Row>
    </>
  );
}

function Colours({ settings, disabled, onChange, round }: Part & { round: number }) {
  const boxed = settings.caption_box !== NO_CAPTION_BOX;

  return (
    <>
      <Row label="Caption text color">
        <Colour
          key={round}
          label="Caption text color"
          value={settings.caption_color}
          disabled={disabled}
          onChange={(color) => onChange({ caption_color: color })}
        />
      </Row>
      <Row label="Caption box" description="Without a box, words get an outline so they stay readable.">
        {boxed ? (
          <Colour
            key={round}
            label="Caption box color"
            value={settings.caption_box}
            disabled={disabled}
            onChange={(color) => onChange({ caption_box: color })}
          />
        ) : null}
        <Switch
          aria-label="Caption box"
          isDisabled={disabled}
          isSelected={boxed}
          onChange={(on) => onChange({ caption_box: on ? DEFAULT_CAPTION_BOX : NO_CAPTION_BOX })}
        />
      </Row>
    </>
  );
}

export function CaptionLook({ round, ...part }: Part & { round: number }) {
  const place = lookOf(part.settings.backdrop, part.settings.captions, part.settings.accent).captions;

  return (
    <>
      <Place {...part} />
      {place === "off" ? null : <Letters {...part} />}
      {place === "box" ? <Colours {...part} round={round} /> : null}
    </>
  );
}
