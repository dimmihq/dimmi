/*
 * One open conversation across three floating panels, resizable on the
 * gaps between them: the thread in the middle, the details beside it with
 * the moves a teammate makes on the case, and Operator on the right for
 * talking the case over with the team's own agent. Details and Operator
 * fold away from the header or by dragging them past their smallest size;
 * each browser remembers its layout. Details start open. On screens too
 * narrow for the side panels, Operator slides over the thread instead.
 * Opening a conversation reads it for the person, so it stops showing as
 * unread; a reply or note is added to the thread once the server has it.
 * While it is open the conversation follows its realtime channel, so a
 * teammate's reply shows without a reload; the header shows who else has
 * it open, and the thread says when the customer is typing. When the
 * customer's time zone is known, a header control reads the thread's
 * times in it. The ticket menu turns it into a ticket (also T), escalates
 * it or adds it to a tracker.
 */
import { RiArrowLeftSLine, RiDeleteBinLine, RiGlobalLine, RiLayoutRightLine, RiSparkling2Line } from "@remixicon/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useEffect, useMemo, useRef, useState } from "react";
import { Panel as Pane } from "react-resizable-panels";

import { Chip } from "@/components/base/badges/chip";
import { Button } from "@/components/base/buttons/button";
import { IconButton } from "@/components/base/buttons/icon-button";
import { Drawer } from "@/components/base/drawer/drawer";
import { useViewing } from "@/features/operator/viewing";
import { ConversationViewers, TypingIndicator } from "@/features/realtime/collision";
import { Panel } from "@/features/shell/page";
import { PaneGroup, PaneHandle } from "@/features/shell/resizable";
import { useEasing } from "@/features/shell/use-easing";
import { useWide } from "@/features/shell/use-wide";
import { TicketMenu } from "@/features/tickets/ticket-menu";
import { useTicketDialogs } from "@/features/tickets/use-ticket-dialogs";
import {
  addNote,
  type Conversation,
  earlierMessages,
  type Message,
  markRead,
  messagesQuery,
  reply,
  retryDelivery,
  snoozeChoicesQuery,
  type Then,
  threadPage,
} from "@/lib/api/inbox";
import { slackDiscussionRoomsQuery } from "@/lib/api/slack-discussions";
import { callerQuery } from "@/lib/api/workspace";
import { useMutationId } from "@/lib/realtime/context";
import { useConversationRealtime } from "@/lib/realtime/use-conversation";
import { cx } from "@/utils/cx";
import { AiBadge } from "./ai-badge";
import { AssignPicker } from "./assign/assign-picker";
import { statusLabel, useCase } from "./case";
import { ComposeBridge } from "./compose-bridge";
import { ConversationMenu } from "./conversation-menu";
import { customerName, subjectOf, toEntry, useInbox } from "./conversations";
import { DetailsPanel } from "./customer/details-panel";
import { DiscussDialog } from "./discuss-dialog";
import { MergeDialog } from "./merge-dialog";
import type { Mode } from "./modes";
import { OperatorPanel } from "./operator-panel";
import { OriginalMessage } from "./original-message";
import { PriorityMenu } from "./priority/priority-menu";
import { RatingChip } from "./rating";
import { SnoozePicker } from "./snooze/snooze-picker";
import { Thread } from "./thread";
import { useThreadSettings } from "./thread/thread-settings";
import { useSidePanes } from "./use-side-panes";
import { useTypingReport } from "./use-typing-report";
import { useWalk } from "./use-walk";
import { useViewTitle } from "./views/view-groups";
import { ViewPicker } from "./views/view-picker";

const visible = { overflow: "visible" } as const;

/*
 * The panes' names, under which each browser remembers their sizes.
 */
const pane = { group: "dimmi:conversation", thread: "thread", details: "details", operator: "operator" } as const;
const pressed = "border-border-button-active bg-background-primary-active";

/*
 * useTimeline reads the conversation's timeline, marks it read once it
 * has loaded, and sends replies and notes, and replies that failed once
 * more, reading everything the inbox shows again once the server has
 * them.
 */
function useTimeline(workspace: string, conversation: Conversation) {
  const queryClient = useQueryClient();
  const mutationId = useMutationId();
  const { data: latest = [], isPending: loading } = useQuery(messagesQuery(workspace, conversation.id));
  const earlier = useEarlier(workspace, conversation.id, latest.length);
  const messages = useMemo(() => {
    if (earlier.items.length === 0) {
      return latest;
    }
    const shown = new Set(latest.map((message) => message.id));
    return [...earlier.items.filter((message) => !shown.has(message.id)), ...latest];
  }, [earlier.items, latest]);
  const refresh = () => queryClient.invalidateQueries({ queryKey: ["workspace", workspace] });
  const read = useMutation({
    mutationFn: () => markRead({ workspace, mutation: mutationId() }, conversation.id),
    onSuccess: refresh,
  });
  const unread = conversation.unread;
  const mark = read.mutate;
  useEffect(() => {
    if (unread) {
      mark();
    }
  }, [unread, mark]);

  const send = async (
    mode: Mode,
    text: string,
    then?: "close" | "snooze",
    files?: string[],
  ): Promise<Message | undefined> => {
    const write = { workspace, mutation: mutationId() };
    if (mode === "note") {
      await addNote(write, conversation.id, text);
      await refresh();
      return undefined;
    }
    const sent = await reply(write, conversation.id, text, await afterReply(then), files);
    await refresh();
    return sent;
  };
  const afterReply = async (then?: "close" | "snooze"): Promise<Then | undefined> => {
    if (then !== "snooze") {
      return then ? { kind: then } : undefined;
    }
    const choices = await queryClient.fetchQuery(snoozeChoicesQuery(workspace, conversation.id));
    const first = choices[0];
    return first ? { kind: "snooze", option: first.key } : undefined;
  };

  const retry = useMutation({
    mutationFn: (message: string) => retryDelivery({ workspace, mutation: mutationId() }, conversation.id, message),
    onSettled: refresh,
  });

  return { entries: messages.map(toEntry), loading, send, retry: retry.mutate, earlier };
}

/*
 * useCanTrash reports whether the teammate may move conversations to the
 * trash.
 */
function useCanTrash(workspace: string): boolean {
  const { data: caller } = useQuery(callerQuery(workspace));
  return caller?.member?.permissions.includes("conversations:delete") ?? false;
}

function TrashButton({ shown, onPress }: { shown: boolean; onPress: () => void }) {
  return shown ? <IconButton size="small" icon={RiDeleteBinLine} aria-label="Move to trash" onClick={onPress} /> : null;
}

/*
 * EarlierButton reads the thread's older messages while there are any.
 */
function EarlierButton({ earlier }: { earlier: ReturnType<typeof useEarlier> }) {
  if (!earlier.more) {
    return null;
  }

  return (
    <div className="flex justify-center pb-3">
      <Button size="small" variant="secondary" disabled={earlier.busy} onClick={earlier.load}>
        Show earlier messages
      </Button>
    </div>
  );
}

/*
 * useEarlier reads the thread's older messages a page at a time, once
 * the latest page came back full. The first call reads the latest page
 * again only for the cursor that leads further back.
 */
function useEarlier(workspace: string, conversation: string, latestCount: number) {
  const [state, setState] = useState<{ for: string; items: Message[]; before: string | null; done: boolean }>({
    for: conversation,
    items: [],
    before: null,
    done: false,
  });
  const current = state.for === conversation ? state : { for: conversation, items: [], before: null, done: false };
  const load = useMutation({
    mutationFn: async () => {
      let before = current.before;
      if (!before) {
        before = (await earlierMessages(workspace, conversation, null)).before;
      }
      if (!before) {
        return { items: [] as Message[], before: null };
      }
      return earlierMessages(workspace, conversation, before);
    },
    onSuccess: (page) =>
      setState((was) => {
        const base = was.for === conversation ? was : { for: conversation, items: [], before: null, done: false };
        return { for: conversation, items: [...page.items, ...base.items], before: page.before, done: !page.before };
      }),
  });
  const more = latestCount >= threadPage && !current.done;

  return { items: current.items, more, busy: load.isPending, load: () => load.mutate() };
}

/*
 * CustomerClock switches the thread's times to the customer's zone, shown
 * only when that zone is known.
 */
function CustomerClock({
  zone,
  customer,
  settings,
}: {
  zone: string | null;
  customer: string;
  settings: ReturnType<typeof useThreadSettings>;
}) {
  if (!zone) {
    return null;
  }

  return (
    <IconButton
      size="small"
      icon={RiGlobalLine}
      className={cx(settings.customerTime && pressed)}
      aria-label={`${customer}'s local time`}
      aria-pressed={settings.customerTime}
      onClick={settings.toggleCustomerTime}
    />
  );
}

/*
 * ThreadTitle names the conversation above its thread: back to the list,
 * the view it came from when the list is hidden, its subject, number and
 * status. The subject comes first: as the title's own width runs short
 * the rating goes, the view crumb folds into a small inbox button, the
 * status leaves the number chip, the agent's badge shortens to its icon
 * and the number chip goes, before the subject is cut. Nothing in the
 * title ever runs under the buttons beside it.
 */
function ThreadTitle({
  view,
  workspace,
  conversation,
  listHidden,
}: {
  view: string;
  workspace: string;
  conversation: Conversation;
  listHidden: boolean;
}) {
  const viewTitle = useViewTitle(workspace, view);

  return (
    <div className="@container -ms-0.5 flex min-w-0 flex-1 items-center gap-2 overflow-x-clip ps-0.5">
      <Link
        to="/d/inbox/$view"
        params={{ view }}
        aria-label="Back to the list"
        className="flex size-8 shrink-0 items-center justify-center rounded-lg text-foreground-icon-secondary outline-none transition-colors duration-150 hover:bg-background-secondary-hover focus-visible:ring-2 focus-visible:ring-border-focus-ring 2xl:hidden"
      >
        <RiArrowLeftSLine aria-hidden className="size-5" />
      </Link>
      {listHidden ? (
        <div className="flex max-w-36 shrink-0 items-center gap-2 @max-lg/thread:hidden">
          <ViewPicker workspace={workspace} view={view} title={viewTitle} crumb />
          <span aria-hidden className="shrink-0 text-body-2-regular text-text-tertiary @max-2xl:hidden">
            /
          </span>
        </div>
      ) : null}
      <h1 className={cx("min-w-12 truncate text-body-medium text-text-primary", !listHidden && "ps-1.5")}>
        {subjectOf(conversation)}
      </h1>
      <Chip variant="caption" color="neutral" className="shrink-0 @max-xs:hidden @max-md/thread:hidden">
        #{conversation.number}
        <span className="whitespace-pre @max-xl:sr-only"> · {statusLabel[conversation.status]}</span>
      </Chip>
      <AiBadge state={conversation.ai_state} reason={conversation.ai_handoff_reason} long />
      <RatingChip workspace={workspace} conversation={conversation.id} className="@max-2xl:hidden" />
    </div>
  );
}

export function ConversationView({
  view,
  workspace,
  conversation,
}: {
  view: string;
  workspace: string;
  conversation: Conversation;
}) {
  useConversationRealtime(conversation.id);
  useViewing("conversation", conversation.id);
  const { userId } = useInbox();
  const typing = useTypingReport(workspace, conversation.id);
  const caze = useCase(workspace, conversation);
  const [snoozing, setSnoozing] = useState(false);
  const [assigning, setAssigning] = useState(false);
  const [merging, setMerging] = useState(false);
  const [discussing, setDiscussing] = useState(false);
  const toggleRef = useRef<() => void>(() => undefined);
  const settings = useThreadSettings(workspace);
  const { toggleEvents } = settings;
  const ticketDialogs = useTicketDialogs();
  const showTicket = ticketDialogs.show;
  const panels = useMemo(
    () => ({
      openSnooze: () => setSnoozing(true),
      openAssign: () => setAssigning(true),
      openMerge: () => setMerging(true),
      openDiscuss: () => setDiscussing(true),
      openTicket: () => showTicket("convert"),
      toggleDetails: () => toggleRef.current(),
      toggleEvents,
    }),
    [toggleEvents, showTicket],
  );
  const canTrash = useCanTrash(workspace);
  const { data: discussionRooms = [] } = useQuery(slackDiscussionRoomsQuery(workspace));
  const walk = useWalk(view, workspace, conversation, caze, panels, canTrash, discussionRooms.length > 0);
  const timeline = useTimeline(workspace, conversation);
  const customer = customerName(conversation.contact);
  const contactZone = conversation.contact.timezone ?? null;
  const sideBySide = useWide(1024);
  const listHidden = !useWide(1536);
  const operatorDefault = useWide(1280);
  const sides = useSidePanes(
    pane.thread,
    { [pane.details]: 360, [pane.operator]: 380 },
    () => document.getElementById(pane.group)?.clientWidth ?? 0,
  );
  const [detailsOpen, setDetailsOpen] = useState(true);
  const [operatorOpen, setOperatorOpen] = useState(operatorDefault);
  const [drawer, setDrawer] = useState(false);
  const [easing, ease] = useEasing();
  const [original, setOriginal] = useState<string | null>(null);

  const toggle = (id: string) => ease(() => sides.toggle(id));
  toggleRef.current = () => toggle(pane.details);
  const toggleOperator = () => (sideBySide ? toggle(pane.operator) : setDrawer(!drawer));
  const operatorShown = sideBySide ? operatorOpen : drawer;

  const thread = (
    <Panel label="Conversation" className="h-full w-full">
      <header className="@container/thread flex h-12 shrink-0 items-center justify-between gap-3 ps-2.5 pe-2.5 pt-[7px]">
        <ThreadTitle view={view} workspace={workspace} conversation={conversation} listHidden={listHidden} />
        <div className="flex shrink-0 items-center gap-2 @max-4xl/thread:gap-1">
          <ConversationViewers conversation={conversation.id} self={userId} />
          <AssignPicker
            workspace={workspace}
            assignee={conversation.assignee?.id ?? null}
            team={conversation.team?.id ?? null}
            isOpen={assigning}
            onOpenChange={setAssigning}
            onMember={caze.assign}
            onTeam={caze.assignTeam}
          />
          <SnoozePicker
            workspace={workspace}
            conversation={conversation.id}
            isOpen={snoozing}
            onOpenChange={setSnoozing}
            onOption={(key) => {
              caze.snoozeWith(key);
              walk.advance();
            }}
            onUntil={(until) => {
              caze.snoozeUntil(until);
              walk.advance();
            }}
          />
          <PriorityMenu priority={conversation.priority} onChange={caze.setPriority} />
          <TicketMenu
            workspace={workspace}
            conversation={conversation.id}
            subject={subjectOf(conversation)}
            dialogs={ticketDialogs}
          />
          <CustomerClock zone={contactZone} customer={customer} settings={settings} />
          {sideBySide ? (
            <IconButton
              size="small"
              icon={RiLayoutRightLine}
              className={cx(detailsOpen && pressed)}
              aria-label={detailsOpen ? "Hide details" : "Show details"}
              aria-pressed={detailsOpen}
              onClick={() => toggle(pane.details)}
            />
          ) : null}
          <TrashButton shown={canTrash} onPress={walk.trash} />
          <ConversationMenu moves={walk} />
          <IconButton
            size="small"
            icon={RiSparkling2Line}
            className={cx(operatorShown && pressed)}
            aria-label="Operator"
            aria-pressed={operatorShown}
            onClick={toggleOperator}
          />
        </div>
      </header>
      <Thread
        conversation={conversation.id}
        entries={timeline.entries}
        loading={timeline.loading}
        earlier={<EarlierButton earlier={timeline.earlier} />}
        customer={customer}
        channel={conversation.channel.name}
        channelType={conversation.channel.type}
        onSend={async (mode, text, then, files) => {
          const sent = await timeline.send(mode, text, then, files);
          if (then) {
            walk.advance();
          }
          return sent;
        }}
        onAskOperator={toggleOperator}
        onTyping={typing}
        onOpenOriginal={setOriginal}
        onRetry={timeline.retry}
        status={<TypingIndicator conversation={conversation.id} nameOf={() => customer} />}
        zone={settings.customerTime ? contactZone : null}
        hideEvents={settings.hideEvents}
      />
      <MergeDialog
        view={view}
        workspace={workspace}
        conversation={conversation}
        isOpen={merging}
        onOpenChange={setMerging}
      />
      <DiscussDialog
        workspace={workspace}
        conversation={conversation}
        isOpen={discussing}
        onOpenChange={setDiscussing}
      />
      {original ? (
        <OriginalMessage
          workspace={workspace}
          conversation={conversation.id}
          message={original}
          onClose={() => setOriginal(null)}
        />
      ) : null}
    </Panel>
  );

  if (!sideBySide) {
    return (
      <ComposeBridge>
        <div className="flex h-full min-w-0 flex-1">
          {thread}
          <Drawer
            isOpen={drawer}
            onOpenChange={setDrawer}
            placement="end"
            size="md"
            aria-label="Operator"
            className="p-0"
          >
            <OperatorPanel
              workspace={workspace}
              conversation={conversation.id}
              onClose={() => setDrawer(false)}
              className="h-full"
            />
          </Drawer>
        </div>
      </ComposeBridge>
    );
  }

  return (
    <ComposeBridge>
      <PaneGroup
        id={pane.group}
        panelIds={[pane.thread, pane.details, pane.operator]}
        easing={easing}
        groupRef={sides.group}
      >
        <Pane id={pane.thread} minSize={360} style={visible} className="flex h-full">
          {thread}
        </Pane>
        <PaneHandle hidden={!detailsOpen} />
        <Pane
          id={pane.details}
          defaultSize={360}
          minSize={300}
          maxSize={560}
          collapsible
          groupResizeBehavior="preserve-pixel-size"
          onResize={(size) => {
            sides.remember(pane.details)(size);
            setDetailsOpen(size.inPixels > 0);
          }}
          style={visible}
          className={cx("flex h-full", !detailsOpen && "invisible")}
        >
          <DetailsPanel
            workspace={workspace}
            conversation={conversation}
            caze={caze}
            onClose={() => toggle(pane.details)}
            onConvert={() => ticketDialogs.show("convert")}
          />
        </Pane>
        <PaneHandle hidden={!operatorOpen} />
        <Pane
          id={pane.operator}
          defaultSize={operatorDefault ? 380 : 0}
          minSize={300}
          maxSize={600}
          collapsible
          groupResizeBehavior="preserve-pixel-size"
          onResize={(size) => {
            sides.remember(pane.operator)(size);
            setOperatorOpen(size.inPixels > 0);
          }}
          style={visible}
          className={cx("flex h-full", !operatorOpen && "invisible")}
        >
          <OperatorPanel
            workspace={workspace}
            conversation={conversation.id}
            onClose={() => toggle(pane.operator)}
            className="h-full w-full"
          />
        </Pane>
      </PaneGroup>
    </ComposeBridge>
  );
}
