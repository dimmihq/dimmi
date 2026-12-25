/*
 * How a public article shows outside the help center: its title in
 * search results, whether search engines list it at all, and the picture
 * its link shows when shared. Without a picture of its own, dimmi draws
 * one from the title, the logo and the brand color. All of it saves, and
 * goes live, with the article.
 */
import { useMutation } from "@tanstack/react-query";

import { Button } from "@/components/base/buttons/button";
import { Input } from "@/components/base/input/input";
import { Label } from "@/components/base/input/label";
import { Switch } from "@/components/base/switch/switch";
import { toast } from "@/components/base/toast/toast";
import { PicturePicker } from "@/features/settings/picture-picker";
import { uploadArticleImage } from "@/lib/api/help-centers";

import type { Draft } from "./docs-format";

/*
 * maxImageBytes is the largest picture the server takes.
 */
const maxImageBytes = 10 * 1024 * 1024;

export function ArticleSharing({
  workspace,
  draft,
  onChange,
}: {
  workspace: string;
  draft: Draft;
  onChange: (change: Partial<Draft>) => void;
}) {
  const upload = useMutation({
    mutationFn: (file: File) => uploadArticleImage(workspace, file),
    onSuccess: (image) => onChange({ image }),
    onError: (error) => toast.error(error.message),
  });

  return (
    <section aria-label="Search and sharing" className="mt-2 flex flex-col gap-4 border-t border-separator-border pt-4">
      <h3 className="text-body-medium text-text-primary">Search and sharing</h3>
      <Input
        label="Search title"
        hint="Shown in search results. Leave it empty to use the article's title."
        placeholder={draft.title}
        value={draft.searchTitle}
        onChange={(searchTitle) => onChange({ searchTitle })}
        maxLength={150}
      />
      <div className="flex items-start justify-between gap-4">
        <div className="flex flex-col gap-0.5">
          <span className="text-body-medium text-text-primary">Hide from search engines</span>
          <span className="text-body-2-regular text-text-tertiary">
            Readers still find it in your help center, and dimmi still answers from it.
          </span>
        </div>
        <Switch
          aria-label="Hide from search engines"
          size="sm"
          isSelected={draft.hidden}
          onChange={(hidden) => onChange({ hidden })}
        />
      </div>
      <div className="flex flex-col gap-2">
        <Label>Social image</Label>
        {draft.image ? (
          <img
            src={draft.image}
            alt="Social preview"
            className="aspect-[1200/630] w-full rounded-xl border border-separator-border object-cover"
          />
        ) : null}
        <p className="text-body-2-regular text-text-tertiary">
          {draft.image
            ? "Shown when someone shares the article's link. 1200 × 630 pixels works best."
            : "When someone shares the link, dimmi shows a picture with the title, your logo and brand color. Upload your own to replace it."}
        </p>
        <div className="flex gap-2">
          <PicturePicker
            maxBytes={maxImageBytes}
            isPending={upload.isPending}
            onPick={(file) => upload.mutate(file)}
            onTooLarge={() => toast.error("The image must be 10 MB or smaller.")}
          >
            {draft.image ? "Replace" : "Upload"}
          </PicturePicker>
          {draft.image ? (
            <Button variant="secondary" size="small" onClick={() => onChange({ image: "" })}>
              Remove
            </Button>
          ) : null}
        </div>
      </div>
    </section>
  );
}
