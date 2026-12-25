/*
 * The marker editor: a screenshot without its marks, the marks on top to
 * move, add and take away, and a crop. Saving draws a new picture, which
 * takes the old one's place in the article's draft; readers keep the old
 * one until the article is published.
 */
import {
  type RemixiconComponentType,
  RiArrowRightUpLine,
  RiBlurOffLine,
  RiCropLine,
  RiDeleteBinLine,
  RiHashtag,
  RiShapeLine,
} from "@remixicon/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { Button } from "@/components/base/buttons/button";
import { Modal, ModalBody, ModalFooter, ModalHeader } from "@/components/base/modal/modal";
import { Skeleton } from "@/components/base/skeleton/skeleton";
import { toast } from "@/components/base/toast/toast";
import {
  type Area,
  type ArticleCapture,
  type CaptureMark,
  captureOriginal,
  type MarkKind,
  markCapture,
} from "@/lib/api/article-captures";
import { cx } from "@/utils/cx";

import { MarkCanvas } from "./mark-canvas";
import { added, fitted, kindNames, smallestCrop, without } from "./marks";

type Tool = MarkKind | "crop";

const tools: { id: Tool; label: string; icon: RemixiconComponentType; hint: string }[] = [
  { id: "arrow", label: kindNames.arrow, icon: RiArrowRightUpLine, hint: "Drag over what the arrow should point at." },
  { id: "box", label: kindNames.box, icon: RiShapeLine, hint: "Drag around what to frame." },
  { id: "number", label: kindNames.number, icon: RiHashtag, hint: "Drag over each step in the order people do them." },
  {
    id: "blur",
    label: kindNames.blur,
    icon: RiBlurOffLine,
    hint: "Drag over private text. Readers can't undo a blur.",
  },
  { id: "crop", label: "Crop", icon: RiCropLine, hint: "Drag around the part readers should see." },
];

/*
 * useOriginal loads the clean picture and gives it an address only this
 * page can open, let go when the editor closes.
 */
function useOriginal(workspace: string, capture: ArticleCapture) {
  const original = useQuery({
    queryKey: ["workspace", workspace, "article-captures", capture.id, "original", capture.taken_at],
    queryFn: () => captureOriginal(workspace, capture.id),
    staleTime: Number.POSITIVE_INFINITY,
  });
  const [address, setAddress] = useState<string | null>(null);
  const blob = original.data;
  useEffect(() => {
    if (!blob) {
      return;
    }
    const made = URL.createObjectURL(blob);
    setAddress(made);
    return () => URL.revokeObjectURL(made);
  }, [blob]);

  return { address, failed: original.isError };
}

function Editing({
  workspace,
  capture,
  onClose,
  onSaved,
}: {
  workspace: string;
  capture: ArticleCapture;
  onClose: () => void;
  onSaved: (capture: ArticleCapture) => void;
}) {
  const original = useOriginal(workspace, capture);
  const [marks, setMarks] = useState<CaptureMark[]>(capture.marks);
  const [crop, setCrop] = useState<Area | null>(capture.crop);
  const [tool, setTool] = useState<Tool>("arrow");
  const [picked, setPicked] = useState<number | null>(null);
  const save = useMutation({
    mutationFn: () => markCapture(workspace, capture.id, { marks, ...(crop ? { crop } : {}) }),
    onSuccess: onSaved,
    onError: (error) => toast.error("Not saved", { description: error.message }),
  });
  const draw = (area: Area) => {
    if (tool === "crop") {
      if (area.width >= smallestCrop && area.height >= smallestCrop) {
        setCrop(area);
      }
      return;
    }
    const next = added(marks, tool, area);
    setMarks(next);
    setPicked(next.length > marks.length ? next.length - 1 : null);
  };
  const remove = (index: number) => {
    setMarks(without(marks, index));
    setPicked(null);
  };

  return (
    <>
      <ModalBody className="flex flex-col gap-3 pb-1">
        <div className="flex flex-wrap items-center gap-1.5">
          <div role="toolbar" aria-label="Marks" className="flex flex-wrap gap-1">
            {tools.map((t) => (
              <button
                key={t.id}
                type="button"
                aria-pressed={tool === t.id}
                onClick={() => setTool(t.id)}
                className={cx(
                  "flex h-8 items-center gap-1.5 rounded-lg px-2.5 text-body-2-medium outline-none focus-visible:ring-2 focus-visible:ring-border-focus-ring",
                  tool === t.id
                    ? "bg-background-tertiary-default text-text-primary"
                    : "text-text-secondary hover:bg-background-secondary-hover",
                )}
              >
                <t.icon aria-hidden className="size-4" />
                {t.label}
              </button>
            ))}
          </div>
          <span className="flex-1" />
          {crop ? (
            <Button variant="secondary" size="xs" onClick={() => setCrop(null)}>
              Show all of it
            </Button>
          ) : null}
          <Button
            variant="secondary"
            size="xs"
            leadingIcon={RiDeleteBinLine}
            disabled={picked === null}
            onClick={() => picked !== null && remove(picked)}
          >
            Remove mark
          </Button>
        </div>
        {original.address ? (
          <MarkCanvas
            image={original.address}
            size={capture}
            marks={marks}
            crop={crop}
            tool={tool}
            picked={picked}
            onPick={setPicked}
            onDraw={draw}
            onChange={(index, mark) => setMarks(marks.map((m, i) => (i === index ? mark : m)))}
            onRemove={remove}
          />
        ) : (
          <div style={fitted(capture)} className="mx-auto">
            {original.failed ? (
              <p className="p-4 text-body-2-regular text-text-secondary">
                The picture could not be loaded. Close this and try again.
              </p>
            ) : (
              <Skeleton className="size-full rounded-xl" />
            )}
          </div>
        )}
        <p className="text-body-2-regular text-text-tertiary">
          {tools.find((t) => t.id === tool)?.hint} Drag a mark to move it, or its corner to resize it.
        </p>
      </ModalBody>
      <ModalFooter>
        <Button variant="secondary" onClick={onClose} disabled={save.isPending}>
          Cancel
        </Button>
        <Button loading={save.isPending} disabled={!original.address} onClick={() => save.mutate()}>
          Save picture
        </Button>
      </ModalFooter>
    </>
  );
}

export function MarkEditor({
  workspace,
  capture,
  onClose,
  onSaved,
}: {
  workspace: string;
  capture: ArticleCapture | null;
  onClose: () => void;
  onSaved: (capture: ArticleCapture) => void;
}) {
  return (
    <Modal
      isOpen={capture !== null}
      onOpenChange={(open) => {
        if (!open) {
          onClose();
        }
      }}
      size="canvas"
    >
      <ModalHeader title="Mark the screenshot" description="Show readers where to look, and hide what is private." />
      {capture ? (
        <Editing key={capture.path} workspace={workspace} capture={capture} onClose={onClose} onSaved={onSaved} />
      ) : null}
    </Modal>
  );
}
