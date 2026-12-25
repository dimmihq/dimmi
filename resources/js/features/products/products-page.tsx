/*
 * The screenshots page: the products Operator visits to picture an
 * article's steps. Each shows how its last sign-in went and whether
 * Operator may change things in its test account. Saving a product
 * signs in right away, since a password that does not work is best found
 * now and not in the middle of an article. An install without a browser
 * says so first.
 */
import { RiAddLine, RiComputerLine, RiMore2Line, RiScreenshot2Line } from "@remixicon/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Chip } from "@/components/base/badges/chip";
import { Button } from "@/components/base/buttons/button";
import { Dropdown, DropdownItem, DropdownPopover, DropdownTrigger } from "@/components/base/dropdown/dropdown";
import { AlertDialog } from "@/components/base/modal/modal";
import { toast } from "@/components/base/toast/toast";
import { hostOf } from "@/features/ai/actions/format";
import { refusal } from "@/features/ai/use-agent";
import { usePermission } from "@/features/settings/inboxes";
import { RowsSkeleton, SettingsPage } from "@/features/settings/layout";
import { useAccount } from "@/features/settings/use-account";
import {
  deleteProductConnection,
  type ProductConnection,
  productConnectionsKey,
  productConnectionsQuery,
  testProductConnection,
} from "@/lib/api/products";

import { ProductModal } from "./product-form";
import { productLook } from "./product-values";

function NoProducts({ manage, onAdd }: { manage: boolean; onAdd: () => void }) {
  return (
    <section
      aria-label="Get started"
      className="flex flex-col items-start gap-4 rounded-2xl bg-background-secondary-default p-4 sm:p-5"
    >
      <span
        aria-hidden
        className="flex size-10 items-center justify-center rounded-full bg-background-primary-default shadow-card"
      >
        <RiScreenshot2Line className="size-5 text-foreground-icon-secondary" />
      </span>
      <div className="flex flex-col gap-1">
        <h2 className="text-headline-medium text-text-primary">Put real screenshots in your articles</h2>
        <p className="max-w-lg text-body-regular text-text-secondary">
          Give Operator a test account in your product. When you ask for an article, it signs in, takes a picture of
          each step and marks where to click. You approve them with the article.
        </p>
      </div>
      {manage ? (
        <Button size="small" leadingIcon={RiAddLine} onClick={onAdd}>
          Connect your product
        </Button>
      ) : (
        <p className="text-body-2-regular text-text-tertiary">Ask an admin to connect your product.</p>
      )}
    </section>
  );
}

function ProductMenu({
  name,
  onTest,
  onChange,
  onRemove,
}: {
  name: string;
  onTest: () => void;
  onChange: () => void;
  onRemove: () => void;
}) {
  const [open, setOpen] = useState(false);
  const items = [
    { label: "Test sign-in", run: onTest },
    { label: "Change details", run: onChange },
    { label: "Remove", run: onRemove, danger: true },
  ];

  return (
    <Dropdown isOpen={open} onOpenChange={setOpen}>
      <DropdownTrigger
        aria-label={`${name} options`}
        className="flex size-8 items-center justify-center rounded-lg hover:bg-background-secondary-hover"
      >
        <RiMore2Line aria-hidden className="size-4 text-foreground-icon-secondary" />
      </DropdownTrigger>
      <DropdownPopover aria-label={`${name} options`} placement="bottom end" className="w-52">
        {items.map((item) => (
          <DropdownItem
            key={item.label}
            onSelect={() => {
              setOpen(false);
              item.run();
            }}
          >
            <span className={item.danger ? "text-body-2-regular text-text-error-primary" : "text-body-2-regular"}>
              {item.label}
            </span>
          </DropdownItem>
        ))}
      </DropdownPopover>
    </Dropdown>
  );
}

function ProductCard({
  connection,
  testing,
  manage,
  onTest,
  onChange,
  onRemove,
}: {
  connection: ProductConnection;
  testing: boolean;
  manage: boolean;
  onTest: () => void;
  onChange: () => void;
  onRemove: () => void;
}) {
  const look = productLook(connection);
  const details = [connection.username, connection.allow_changes ? "May make changes" : "Only looks"];

  return (
    <section aria-label={connection.name} className="flex flex-col rounded-2xl bg-background-secondary-default">
      <header className="flex min-h-[64px] items-center gap-3 py-3 ps-3 pe-2.5">
        <span
          aria-hidden
          className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-background-primary-default shadow-card"
        >
          <RiComputerLine className="size-4.5 text-foreground-icon-secondary" />
        </span>
        <div className="flex min-w-0 flex-1 flex-col">
          <h3 className="truncate text-body-medium text-text-primary">{connection.name}</h3>
          <span className="truncate text-body-2-regular text-text-secondary">
            <bdi dir="ltr">{hostOf(connection.address)}</bdi>
            {` · ${details.filter(Boolean).join(" · ")}`}
          </span>
        </div>
        <Chip variant="caption" color={testing ? "neutral" : look.tone}>
          {testing ? "Signing in…" : look.label}
        </Chip>
        {manage ? <ProductMenu name={connection.name} onTest={onTest} onChange={onChange} onRemove={onRemove} /> : null}
      </header>
      {connection.last_error && !testing ? (
        <p className="border-t border-separator-border p-3 text-body-2-regular text-text-secondary">
          {connection.last_error}
        </p>
      ) : null}
    </section>
  );
}

/*
 * useProducts are the page's moves: signing in to test a product, one at
 * a time per product, and removing one.
 */
function useProducts(workspace: string) {
  const client = useQueryClient();
  const refresh = () => client.invalidateQueries({ queryKey: productConnectionsKey(workspace) });
  const [testing, setTesting] = useState<string[]>([]);
  const test = useMutation({
    mutationFn: (connection: ProductConnection) => testProductConnection(workspace, connection.id),
    onMutate: ({ id }) => setTesting((ids) => [...ids, id]),
    onSuccess: (result) => {
      if (result.last_error) {
        toast.error(`Could not sign in to ${result.name}`, { description: result.last_error });
      } else {
        toast.success(`Signed in to ${result.name}`);
      }
    },
    onError: (error) => toast.error("Sign-in not tested", { description: refusal(error, "Try again.") }),
    onSettled: async (_result, _error, { id }) => {
      await refresh();
      setTesting((ids) => ids.filter((other) => other !== id));
    },
  });
  const remove = async (connection: ProductConnection) => {
    try {
      await deleteProductConnection(workspace, connection.id);
    } catch (error) {
      toast.error("Not removed", { description: refusal(error, "Try again.") });
      throw error;
    }
    toast.success(`${connection.name} removed`);
    await refresh();
  };

  return { testing, test: test.mutate, remove, refresh };
}

type Dialog = { kind: "form" | "remove"; connection?: ProductConnection };

export function ProductsSettings() {
  const workspace = useAccount().workspace.id;
  const products = useQuery({ ...productConnectionsQuery(workspace), enabled: workspace !== "" });
  const manage = usePermission(workspace, "ai_actions:manage");
  const moves = useProducts(workspace);
  const [dialog, setDialog] = useState<Dialog>({ kind: "form" });
  const [open, setOpen] = useState(false);
  const show = (next: Dialog) => {
    setDialog(next);
    setOpen(true);
  };
  const list = products.data?.data ?? [];
  const browser = products.data?.browser_available ?? true;

  return (
    <SettingsPage
      title="Screenshots"
      description="Where Operator goes to take the pictures in your articles."
      actions={
        manage && list.length > 0 ? (
          <Button size="small" variant="secondary" leadingIcon={RiAddLine} onClick={() => show({ kind: "form" })}>
            Connect a product
          </Button>
        ) : null
      }
    >
      <div className="flex flex-col gap-3">
        {browser ? null : (
          <p className="rounded-2xl bg-background-secondary-default p-4 text-body-2-regular text-text-secondary">
            This server has no browser yet, so Operator can't take screenshots. Whoever runs it needs to set{" "}
            <code className="font-mono" dir="ltr">
              ai.knowledge.browser_url
            </code>
            .
          </p>
        )}
        {products.isPending ? (
          <div aria-busy className="flex flex-col rounded-2xl bg-background-secondary-default ps-3">
            <RowsSkeleton rows={2} />
          </div>
        ) : null}
        {products.isError && !products.data ? (
          <p className="rounded-2xl bg-background-secondary-default p-4 text-body-2-regular text-text-secondary">
            Your products could not be loaded. Reload the page to try again.
          </p>
        ) : null}
        {products.data && list.length === 0 ? (
          <NoProducts manage={manage} onAdd={() => show({ kind: "form" })} />
        ) : null}
        {list.map((connection) => (
          <ProductCard
            key={connection.id}
            connection={connection}
            testing={moves.testing.includes(connection.id)}
            manage={manage}
            onTest={() => moves.test(connection)}
            onChange={() => show({ kind: "form", connection })}
            onRemove={() => show({ kind: "remove", connection })}
          />
        ))}
      </div>
      <ProductModal
        workspace={workspace}
        isOpen={open && dialog.kind === "form"}
        connection={dialog.connection}
        onClose={() => setOpen(false)}
        onSaved={async (saved) => {
          setOpen(false);
          await moves.refresh();
          if (browser && saved.username) {
            moves.test(saved);
          }
        }}
      />
      <AlertDialog
        isOpen={open && dialog.kind === "remove"}
        onOpenChange={setOpen}
        title={`Remove ${dialog.connection?.name ?? "product"}?`}
        description="dimmi forgets its address and password. Pictures already in your articles stay, but can't be taken again."
        confirmLabel="Remove"
        pendingLabel="Removing…"
        onConfirm={async () => {
          if (dialog.connection) {
            await moves.remove(dialog.connection);
          }
        }}
      />
    </SettingsPage>
  );
}
