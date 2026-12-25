/*
 * The article writer, loaded on its own so the docs list opens without
 * it. It draws the article with the help center's own stylesheet and
 * brand, so what a teammate writes looks the way readers will see it.
 * Selecting text raises a small bar for marks, headings, quotes and
 * links; a slash, or the plus beside an empty line, opens every block by
 * name, callouts and pictures too. Pictures can also be pasted or
 * dropped in, resized from their sides, placed in the column and
 * swapped for another file; a screenshot Operator took can be marked and
 * taken again. Markdown shortcuts work as they type, yet nobody has to
 * know Markdown: what they see is kept as Markdown behind the scenes.
 * The writer owns its document once open: value is only where it starts,
 * so a slow render never puts older words back under the caret. To load
 * other words, such as a restored version, the page opens a new writer.
 * A change request waiting on the article is drawn inside it: what it
 * removes struck through in red, what it adds in green.
 */
import { type Editor, EditorContent, useEditor } from "@tiptap/react";
import { type CSSProperties, useEffect, useRef, useState } from "react";

import { CaptureButtons } from "@/features/help-center/captures/capture-buttons";
import { MarkEditor } from "@/features/help-center/captures/mark-editor";
import { useCaptureTools } from "@/features/help-center/captures/use-capture-tools";
import { type Suggested, suggestionExtension } from "@/features/inbox/composer/suggestion-extension";
import { SuggestionList } from "@/features/inbox/composer/suggestion-list";

import { articleExtensions, articleMarkdown, asOpened } from "./article-markdown";
import { ChangeRequest, changeRequestKey } from "./change-request";
import { resolveEmbed } from "./embed-providers";
import { findCommands, runCommand, type SlashCommand } from "./slash-commands";
import { imagesOf, useImageUpload } from "./use-image-upload";
import { BlockPlus, ImageBar, SelectionBar } from "./writer-menus";

export interface ArticleWriterProps {
  workspace: string;
  value: string;
  label: string;
  brand?: string;
  onChange: (markdown: string) => void;
  // proposed is a requested change to the article, in Markdown.
  proposed?: string | null;
  // whole draws the whole article as requested, for a new one.
  whole?: boolean;
}

/*
 * showChange scrolls to the first added passage the request did not have
 * before, so a change made while the teammate watches is never off screen.
 */
function showChange(root: HTMLElement, before: string) {
  const plain = (text: string) => text.replace(/[*_`#>\-\s]+/g, " ").trim();
  const earlier = plain(before);
  const added = [...root.querySelectorAll<HTMLElement>(".change-added")];
  const fresh = added.find((el) => !earlier.includes(plain(el.textContent ?? "")));
  (fresh ?? added[0])?.scrollIntoView({ block: "center", behavior: "smooth" });
}

/*
 * pasteEmbed embeds a pasted video or demo link when it is all that was
 * pasted and the caret sits on an empty line, and reports whether it did.
 */
function pasteEmbed(editor: Editor, text: string | undefined): boolean {
  const link = text?.trim() ?? "";
  const { $from, empty } = editor.state.selection;
  const blank = $from.parent.type.name === "paragraph" && $from.parent.content.size === 0;
  if (!empty || !blank || /\s/.test(link) || !resolveEmbed(link)) {
    return false;
  }

  return editor.chain().focus().insertEmbed(link).run();
}

/*
 * dropPosition is where in the document a drop landed, if anywhere.
 */
function dropPosition(editor: Editor, event: DragEvent): number | undefined {
  return editor.view.posAtCoords({ left: event.clientX, top: event.clientY })?.pos;
}

export default function ArticleWriter({
  workspace,
  value,
  label,
  brand,
  onChange,
  proposed = null,
  whole = false,
}: ArticleWriterProps) {
  const [slash, setSlash] = useState<Suggested<SlashCommand> | null>(null);
  const changed = useRef(onChange);
  changed.current = onChange;
  const opened = useRef({ source: value, written: value });
  const images = useImageUpload(workspace);
  const captures = useCaptureTools(workspace);
  const editorRef = useRef<Editor | null>(null);
  const pickImage = () => {
    if (editorRef.current) {
      images.pick(editorRef.current);
    }
  };

  const editor = useEditor({
    extensions: articleExtensions([
      suggestionExtension<SlashCommand>({
        name: "slashCommand",
        char: "/",
        minLength: 0,
        find: (query) => findCommands(query),
        content: () => "",
        apply: (e, range, command) => runCommand(e, range, command, { pickImage }),
        onChange: setSlash,
      }),
      ChangeRequest,
    ]),
    content: value,
    contentType: "markdown",
    editorProps: {
      attributes: {
        role: "textbox",
        "aria-multiline": "true",
        "aria-label": label,
        class: "prose min-h-[40vh] pb-24 outline-none",
      },
      handlePaste: (_, event) => {
        const files = imagesOf(event.clipboardData?.files);
        if (files.length === 0 && editorRef.current) {
          return pasteEmbed(editorRef.current, event.clipboardData?.getData("text/plain"));
        }
        if (!editorRef.current) {
          return false;
        }
        images.upload(editorRef.current, files);
        return true;
      },
      handleDrop: (_, event, _slice, moved) => {
        const files = imagesOf(event.dataTransfer?.files);
        if (moved || files.length === 0 || !editorRef.current) {
          return false;
        }
        event.preventDefault();
        images.upload(editorRef.current, files, dropPosition(editorRef.current, event));
        return true;
      },
    },
    onCreate: ({ editor: e }) => {
      opened.current = { source: value, written: articleMarkdown(e.getMarkdown()) };
    },
    onUpdate: ({ editor: e }) => changed.current(asOpened(articleMarkdown(e.getMarkdown()), opened.current)),
  });
  editorRef.current = editor;

  const shown = useRef<string | null>(null);
  useEffect(() => {
    if (!editor) {
      return;
    }
    // The writer can hand over an editor that is not mounted yet, or one
    // already torn down while React mounts it a second time.
    const send = () => {
      if (editor.isDestroyed) {
        return;
      }
      const parsed = proposed === null || !editor.markdown ? null : editor.markdown.parse(proposed);
      const node = parsed ? editor.state.schema.nodeFromJSON(parsed) : null;
      editor.view.dispatch(editor.state.tr.setMeta(changeRequestKey, { proposed: node, whole }));
      // A request that changed while the article is open, as when Operator
      // edits it for the teammate, is brought into view where it changed.
      const before = shown.current;
      shown.current = proposed;
      if (before !== null && proposed !== null && before !== proposed) {
        window.requestAnimationFrame(() => showChange(editor.view.dom, before));
      }
    };
    if (editor.isInitialized) {
      send();
      return;
    }
    editor.on("create", send);
    return () => {
      editor.off("create", send);
    };
  }, [editor, proposed, whole]);

  if (!editor) {
    return null;
  }

  const style = brand ? ({ "--brand": brand } as CSSProperties) : undefined;

  return (
    <div className="article-brand relative" style={style}>
      <SelectionBar editor={editor} />
      <ImageBar
        editor={editor}
        onReplace={() => images.pickReplacement(editor)}
        tools={(src) => <CaptureButtons workspace={workspace} editor={editor} src={src} tools={captures} />}
      />
      <MarkEditor
        workspace={workspace}
        capture={captures.marking}
        place={captures.where}
        onClose={captures.close}
        onSaved={captures.saved}
      />
      <BlockPlus editor={editor} />
      <SuggestionList
        label="Blocks"
        suggested={slash}
        keyOf={(command) => command.id}
        render={(command) => (
          <>
            <span className="flex size-8 shrink-0 items-center justify-center rounded-lg border border-border-button-default bg-background-primary-default">
              <command.icon aria-hidden className="size-4 text-foreground-icon-secondary" />
            </span>
            <span className="flex min-w-0 flex-col">
              <span className="truncate text-body-medium text-text-primary">{command.label}</span>
              <span className="truncate text-body-2-regular text-text-tertiary">{command.hint}</span>
            </span>
          </>
        )}
      />
      <input
        ref={images.input}
        type="file"
        accept="image/png,image/jpeg,image/gif,image/webp"
        multiple
        hidden
        aria-label="Upload an image"
        onChange={(event) => {
          images.chosen(editor, imagesOf(event.target.files));
          event.target.value = "";
        }}
      />
      {images.uploading > 0 ? (
        <p role="status" className="mb-3 text-body-2-regular text-text-tertiary">
          Uploading {images.uploading === 1 ? "an image" : `${images.uploading} images`}…
        </p>
      ) : null}
      <EditorContent editor={editor} />
    </div>
  );
}
