/*
 * The marker editor: the screenshot fills the window, without its marks,
 * and the marks lie on top to move, add and take away. Done draws a new
 * picture, which takes the old one's place in the article's draft;
 * readers keep the old one until the article is published.
 */
import { useMutation } from "@tanstack/react-query";
import { type RefObject, useCallback, useLayoutEffect, useRef, useState } from "react";
import { Dialog, Modal, ModalOverlay } from "react-aria-components";

import { toast } from "@/components/base/toast/toast";
import { type ArticleCapture, type CaptureMark, markCapture } from "@/lib/api/article-captures";
import { cx } from "@/utils/cx";

import { BottomBar, LeaveQuestion, TopBar } from "./editor-chrome";
import type { Tool } from "./editor-tools";
import { LabelField } from "./label-field";
import { MarkBar } from "./mark-bar";
import { MarkCanvas } from "./mark-canvas";
import { added, type Look, mostMarks, moved, numbered, without } from "./marks";
import { fly, useGlide, useStage, useWheelZoom, zoomStep } from "./stage";
import { useEditorKeys } from "./use-editor-keys";
import { useGestures } from "./use-gestures";
import { type Marking, useMarking } from "./use-marking";
import { useOriginal } from "./use-original";

/* wholeOr leaves out a crop that cuts nothing away. */
function wholeOr({ marks, crop }: Marking, { width, height }: ArticleCapture): Marking {
  return { marks, crop: crop && (crop.width < width - 1 || crop.height < height - 1) ? crop : null };
}

type Props = {
  workspace: string;
  capture: ArticleCapture;
  /* Where the picture is on the page, for it to grow out of and go back to. */
  place: () => DOMRect | null;
  onClose: () => void;
  /* Puts the new picture in the article, and resolves once it shows there. */
  onSaved: (capture: ArticleCapture) => Promise<void>;
};

type Entrance = Pick<Props, "place" | "onClose"> & {
  root: RefObject<HTMLDivElement | null>;
  stage: RefObject<HTMLDivElement | null>;
};

/* useEntrance grows the picture out of the page, and puts it back on the way out. */
function useEntrance({ root, stage, place, onClose }: Entrance) {
  const [open, setOpen] = useState(false);
  useLayoutEffect(() => {
    if (stage.current) {
      void fly(stage.current, place(), false);
    }
    setOpen(true);
    root.current?.focus({ preventScroll: true });
  }, [place, root, stage]);
  const shut = useCallback(async () => {
    setOpen(false);
    if (stage.current) {
      await fly(stage.current, place(), true);
    }
    onClose();
  }, [place, onClose, stage]);

  return { open, shut };
}

function Editing({ workspace, capture, place, onClose, onSaved }: Props) {
  const { picture, failed } = useOriginal(workspace, capture);
  const marking = useMarking(capture);
  const { marks, crop } = marking;
  const [tool, setTool] = useState<Tool>("select");
  const [picked, setPicked] = useState<number | null>(null);
  const [writing, setWriting] = useState<number | null>(null);
  const [look, setLook] = useState<Look>({ color: "red", size: "medium" });
  const [ratio, setRatio] = useState<number | null>(null);
  const [original, setOriginal] = useState(false);
  const [panning, setPanning] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const before = useRef<Marking["crop"]>(null);
  const root = useRef<HTMLDivElement>(null);
  const scroller = useRef<HTMLDivElement>(null);
  const stage = useRef<HTMLDivElement>(null);
  const svg = useRef<SVGSVGElement>(null);

  const all = { x: 0, y: 0, width: capture.width, height: capture.height };
  const kept = crop ?? all;
  const view = useGlide(tool === "crop" ? all : kept);
  const { scale, zoom, zoomTo } = useStage(scroller, stage, view);

  const { open, shut } = useEntrance({ root, stage, place, onClose });

  const save = useMutation({
    mutationFn: () =>
      markCapture(workspace, capture.id, { marks, crop: wholeOr({ marks, crop }, capture).crop ?? undefined }),
    onSuccess: async (saved) => {
      await onSaved(saved);
      await shut();
    },
    onError: (error) => toast.error("Not saved", { description: error.message }),
  });

  const pick = (index: number | null) => {
    setPicked(index);
    const mark = index === null ? undefined : marks[index];
    if (mark && mark.kind !== "blur") {
      setLook({ color: mark.color ?? "red", size: mark.size ?? "medium" });
    }
  };
  /* written puts the label down, or takes it away when it says nothing. */
  const written = () => {
    const said = marks.filter((mark) => mark.kind !== "text" || mark.text?.trim());
    setWriting(null);
    marking.keep({ marks: said, crop });
    if (said.length < marks.length) {
      setPicked(null);
    }
    root.current?.focus({ preventScroll: true });
  };
  const choose = (next: Tool) => {
    if (next === tool) {
      return;
    }
    if (next === "crop") {
      before.current = crop;
      setRatio(null);
      zoomTo(1);
      marking.show({ marks, crop: kept });
    } else if (tool === "crop") {
      marking.keep(wholeOr({ marks, crop }, capture));
    }
    if (next !== "select") {
      setPicked(null);
    }
    setTool(next);
  };
  const uncrop = () => {
    marking.show({ marks, crop: before.current });
    setTool("select");
  };
  const travel = (step: () => void) => {
    if (tool === "crop") {
      uncrop();
      return;
    }
    setPicked(null);
    step();
  };
  const remove = () => {
    if (picked !== null) {
      marking.keep({ marks: without(marks, picked), crop });
      setPicked(null);
    }
  };
  const change = (mark: CaptureMark) => marking.keep({ marks: marks.map((m, i) => (i === picked ? mark : m)), crop });
  const chosen = picked === null ? undefined : marks[picked];
  const copy = () => {
    if (chosen && marks.length < mostMarks) {
      marking.keep({ marks: numbered(added(marks, moved(chosen, { x: 18, y: 18 }, capture))), crop });
      setPicked(marks.length);
    }
  };
  const leave = () => {
    if (tool === "crop") {
      uncrop();
    } else if (marking.changed) {
      setLeaving(true);
    } else {
      void shut();
    }
  };
  /* back lets go of one thing at a time: the tool, then the mark, then the picture. */
  const back = () => {
    if (tool === "select" && picked !== null) {
      setPicked(null);
    } else if (tool === "select" || tool === "crop") {
      leave();
    } else {
      choose("select");
    }
  };

  const gestures = useGestures({
    marking,
    size: capture,
    view: kept,
    elements: capture.elements,
    tool,
    look,
    ratio,
    scale,
    panning,
    picked,
    scroller,
    onPick: pick,
    onTool: setTool,
    onWrite: setWriting,
  });

  const { onKeyDown, onKeyUp } = useEditorKeys({
    off: save.isPending,
    asking: leaving,
    onStay: () => setLeaving(false),
    onBack: back,
    onTool: choose,
    onRemove: remove,
    onCopy: copy,
    onUndo: () => travel(marking.undo),
    onRedo: () => travel(marking.redo),
    onDone: () => save.mutate(),
    onZoom: (step) => zoomTo(step === 0 ? 1 : zoom * zoomStep ** step),
    onPan: setPanning,
    onNudge: (by) => chosen && change(moved(chosen, by, capture)),
    onEnter: () => {
      if (tool === "crop") {
        choose("select");
      } else if (chosen?.kind === "text") {
        setWriting(picked);
      }
    },
  });
  useWheelZoom(scroller, zoom, zoomTo);

  const label = writing === null ? undefined : marks[writing];
  const idle = ![gestures.busy, label !== undefined, original, tool === "crop"].includes(true);
  const shown = cx("transition-[opacity,translate] duration-300", open ? "opacity-100" : "opacity-0");

  return (
    // biome-ignore lint/a11y/noStaticElementInteractions: the keys work wherever the focus is in the editor
    <div
      ref={root}
      tabIndex={-1}
      dir="ltr"
      className="absolute inset-0 text-white outline-none"
      onKeyDown={onKeyDown}
      onKeyUp={onKeyUp}
    >
      <div aria-hidden className={cx("absolute inset-0 bg-neutral-950", shown)} />
      <div
        ref={scroller}
        className="absolute inset-x-0 top-16 bottom-29 flex overflow-auto [scrollbar-width:none]"
        onPointerDown={(event) => {
          if (event.target === event.currentTarget) {
            setPicked(null);
          }
        }}
      >
        <div
          ref={stage}
          style={{ width: view.width * scale, height: view.height * scale }}
          className="relative m-auto shrink-0 origin-top-left"
        >
          <MarkCanvas
            image={picture?.address ?? null}
            waiting={capture.path}
            blurred={picture?.blurred ?? null}
            size={capture}
            view={view}
            scale={scale}
            marks={marks}
            crop={crop}
            tool={tool}
            picked={picked}
            writing={writing}
            original={original}
            panning={panning}
            gestures={gestures}
            svg={svg}
            onPick={pick}
          />
          {label ? (
            <LabelField
              mark={label}
              view={view}
              scale={scale}
              onType={(text) =>
                marking.show({ marks: marks.map((m, i) => (i === writing ? { ...m, text } : m)), crop })
              }
              onDone={written}
            />
          ) : null}
        </div>
      </div>
      <div className={shown}>
        <TopBar
          title={capture.page_title || "Screenshot"}
          view={kept}
          zoom={scale}
          undo={marking.canUndo}
          redo={marking.canRedo}
          saving={save.isPending}
          ready={picture !== null}
          onUndo={() => travel(marking.undo)}
          onRedo={() => travel(marking.redo)}
          onZoom={(step) => zoomTo(step === 0 ? 1 : zoom * zoomStep ** step)}
          onOriginal={setOriginal}
          onClose={leave}
          onDone={() => save.mutate()}
        />
        <BottomBar
          tool={tool}
          full={marks.length >= mostMarks}
          onTool={choose}
          crop={kept}
          size={capture}
          ratio={ratio}
          onRatio={setRatio}
          onCrop={(next) => marking.show({ marks, crop: next })}
          onApply={() => choose("select")}
        />
        {chosen && idle ? (
          <MarkBar
            mark={chosen}
            svg={svg}
            scroller={scroller}
            onChange={(next) => {
              setLook({ ...look, ...next });
              change({ ...chosen, ...next });
            }}
            onCopy={copy}
            onRemove={remove}
          />
        ) : null}
        {leaving ? (
          <LeaveQuestion
            onStay={() => {
              setLeaving(false);
              root.current?.focus({ preventScroll: true });
            }}
            onLeave={() => void shut()}
          />
        ) : null}
        <p
          role="alert"
          className="absolute inset-x-0 top-1/2 z-10 text-center text-body-medium text-white empty:hidden"
        >
          {failed ? "The picture could not be loaded. Close this and try again." : null}
        </p>
      </div>
    </div>
  );
}

export function MarkEditor({ capture, ...props }: Omit<Props, "capture"> & { capture: ArticleCapture | null }) {
  return capture ? (
    <ModalOverlay isOpen isKeyboardDismissDisabled className="fixed inset-0 z-100">
      <Modal className="absolute inset-0 outline-none">
        <Dialog aria-label="Mark the screenshot" className="absolute inset-0 outline-none">
          <Editing key={capture.path} capture={capture} {...props} />
        </Dialog>
      </Modal>
    </ModalOverlay>
  ) : null;
}
