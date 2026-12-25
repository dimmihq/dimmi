/*
 * A moment of a video as the settings make it look: the product in its
 * place on the background, something pointed out in the highlight color,
 * and a caption in the language that is spoken. The product is drawn with
 * plain shapes, since only what is around it changes.
 */
import { RiCursorFill } from "@remixicon/react";

import type { VideoBackdrop, VideoCaptions } from "@/lib/api/videos";
import { cx } from "@/utils/cx";

import { lookOf } from "./look";

function Bar({ className }: { className: string }) {
  return <span className={cx("rounded-full bg-[#e2e8f0]", className)} />;
}

function Product({ accent }: { accent: string }) {
  return (
    <div className="flex size-full">
      <div className="flex w-[18%] flex-col gap-[7%] border-[#e2e8f0] border-e bg-[#f8fafc] p-[2.5%]">
        <Bar className="mb-[8%] h-[3cqh] w-3/4 bg-[#cbd5e1]" />
        <Bar className="h-[2cqh] w-full" />
        <Bar className="h-[2cqh] w-4/5" />
        <Bar className="h-[2cqh] w-full" />
        <Bar className="h-[2cqh] w-3/5" />
      </div>
      <div className="flex flex-1 flex-col gap-[6%] p-[3.5%]">
        <div className="flex items-center justify-between">
          <Bar className="h-[3.4cqh] w-1/3 bg-[#cbd5e1]" />
          <span className="relative">
            <span
              className="flex h-[7cqh] w-[17cqw] items-center justify-center rounded-[0.8cqw] bg-[#1e293b]"
              style={{ boxShadow: `0 0 0 0.35cqw #fff, 0 0 0 0.8cqw ${accent}` }}
            >
              <span className="h-[1.8cqh] w-1/2 rounded-full bg-white/80" />
            </span>
            <RiCursorFill
              aria-hidden
              className="absolute -end-[0.5cqw] -bottom-[3.5cqh] size-[4cqw] text-[#141418] drop-shadow"
            />
          </span>
        </div>
        <div className="grid flex-1 grid-cols-3 gap-[3%]">
          {[3, 2, 1].map((cards) => (
            <div key={cards} className="flex flex-col gap-[5%] rounded-[1cqw] bg-[#f1f5f9] p-[6%]">
              {[1, 2, 3].slice(0, cards).map((card) => (
                <div key={card} className="flex flex-col gap-[1.4cqh] rounded-[0.7cqw] bg-white p-[8%] shadow-xs">
                  <Bar className="h-[1.6cqh] w-4/5" />
                  <Bar className="h-[1.6cqh] w-1/2" />
                </div>
              ))}
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

export function VideoPreview({
  backdrop,
  captions,
  accent,
  caption,
  language,
}: {
  backdrop: VideoBackdrop;
  captions: VideoCaptions;
  accent: string;
  caption: string;
  language: string;
}) {
  const look = lookOf(backdrop, captions, accent);
  const { left, top, width, height, round } = look.panel;

  return (
    <div
      role="img"
      aria-label="Preview of a video with these settings"
      className="relative aspect-video w-full overflow-hidden rounded-2xl ring-1 ring-border-button-default ring-inset"
      style={{ background: look.background, containerType: "size" }}
    >
      <div
        dir="ltr"
        className={cx("absolute overflow-hidden bg-white", round && "rounded-[0.9cqw] shadow-dropdown")}
        style={{ left: `${left}%`, top: `${top}%`, width: `${width}%`, height: `${height}%` }}
      >
        <Product accent={accent} />
      </div>
      {look.captions === "off" ? null : (
        <div
          className={cx(
            "absolute inset-x-0 flex justify-center text-[1.95cqw] leading-tight",
            look.captions === "below" ? "bottom-0 h-[10.4%] items-center" : "bottom-[8%] items-end",
          )}
        >
          <span
            dir="auto"
            lang={language}
            className={cx("font-medium", look.captions === "box" && "rounded-[0.75cqw] px-[1.5cqw] py-[0.7cqw]")}
            style={
              look.captions === "box"
                ? { color: "#fff", background: "rgba(10,14,24,.82)" }
                : { color: look.light ? "#fff" : "#0f172a" }
            }
          >
            {caption}
          </span>
        </div>
      )}
    </div>
  );
}
