import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useRouter } from "expo-router";
import { useCallback, useRef, useState } from "react";
import { ActivityIndicator, FlatList, StyleSheet, View } from "react-native";

import { ConversationRow } from "@/features/inbox/conversation-row";
import { type Filter, FilterRow, openFilter, useFilters } from "@/features/inbox/filters";
import { TicketRow } from "@/features/inbox/ticket-row";
import { messageOf } from "@/lib/api/client";
import { type Conversation, conversationsQuery } from "@/lib/api/inbox";
import { type Ticket, ticketsQuery } from "@/lib/api/tickets";
import { membersQuery } from "@/lib/api/workspace";
import { useSession } from "@/lib/session";
import { useNow } from "@/lib/use-now";
import { useSettled } from "@/lib/use-settled";
import { TitleBar } from "@/ui/bars";
import { SearchField } from "@/ui/field";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";

type Row = { kind: "conversation"; conversation: Conversation } | { kind: "ticket"; ticket: Ticket };

/*
 * useRows reads what the filter lists, narrowed by the search, as rows of
 * one list, so the search and filters above them stay put when the filter
 * changes.
 */
function useRows(workspace: string, filter: Filter, search: string) {
  const conversations = useInfiniteQuery({
    ...conversationsQuery(workspace, { ...(filter.list ?? { view: "all", status: "open" }), search }),
    enabled: filter.list !== null,
  });
  const tickets = useInfiniteQuery({ ...ticketsQuery(workspace, search), enabled: filter.list === null });
  if (filter.list) {
    const rows = conversations.data?.pages.flatMap((page) => page.data) ?? [];

    return { query: conversations, rows: rows.map((conversation): Row => ({ kind: "conversation", conversation })) };
  }
  const rows = tickets.data?.pages.flatMap((page) => page.data) ?? [];

  return { query: tickets, rows: rows.map((ticket): Row => ({ kind: "ticket", ticket })) };
}

function emptyWords(filter: Filter, search: string): string {
  if (filter.list) {
    return search ? "No conversations match." : "Nothing here.";
  }

  return search ? "No tickets match." : "No open tickets.";
}

export default function InboxScreen() {
  const router = useRouter();
  const colors = useColors();
  const now = useNow();
  const { workspace: current } = useSession();
  const workspace = current ?? "";
  const [filter, setFilter] = useState<Filter>(openFilter);
  const [typed, setTyped] = useState("");
  const [scrolled, setScrolled] = useState(false);
  const [pulled, setPulled] = useState(false);
  const search = useSettled(typed.trim());
  const filters = useFilters(workspace);
  const { query, rows } = useRows(workspace, filter, search);
  const { data: members } = useQuery({ ...membersQuery(workspace), enabled: filter.list === null });
  const list = useRef<FlatList<Row>>(null);
  const openConversation = useCallback(
    (id: string) => router.push({ pathname: "/conversation/[id]", params: { id } }),
    [router],
  );
  const openTicket = useCallback((id: string) => router.push({ pathname: "/ticket/[id]", params: { id } }), [router]);
  const pick = (next: Filter) => {
    setFilter(next);
    list.current?.scrollToOffset({ offset: 0, animated: false });
  };

  return (
    <View style={styles.screen}>
      <TitleBar title="Inbox" line={scrolled} />
      <FlatList
        ref={list}
        data={rows}
        extraData={[now, members]}
        keyExtractor={(row) => (row.kind === "ticket" ? row.ticket.id : row.conversation.id)}
        renderItem={({ item }) =>
          item.kind === "ticket" ? (
            <TicketRow
              ticket={item.ticket}
              assignee={members?.find((m) => m.id === item.ticket.assignee_id)}
              now={now}
              onOpen={openTicket}
            />
          ) : (
            <ConversationRow
              workspace={workspace}
              conversation={item.conversation}
              now={now}
              onOpen={openConversation}
            />
          )
        }
        ListHeaderComponent={
          <View style={styles.header}>
            <View style={styles.search}>
              <SearchField
                label={filter.list ? "Search conversations" : "Search tickets"}
                start={typed}
                onChange={setTyped}
              />
            </View>
            <FilterRow filters={filters} current={filter.key} onPick={pick} />
          </View>
        }
        ListEmptyComponent={
          query.isPending ? (
            <ActivityIndicator color={colors.text3} style={styles.empty} />
          ) : (
            <Text color="text2" style={[styles.empty, styles.words]}>
              {query.error ? messageOf(query.error) : emptyWords(filter, search)}
            </Text>
          )
        }
        ListFooterComponent={
          query.isFetchingNextPage ? <ActivityIndicator color={colors.text3} style={styles.more} /> : undefined
        }
        refreshing={pulled}
        onRefresh={() => {
          setPulled(true);
          void query.refetch().finally(() => setPulled(false));
        }}
        onScroll={({ nativeEvent }) => setScrolled(nativeEvent.contentOffset.y > 8)}
        scrollEventThrottle={32}
        onEndReachedThreshold={0.6}
        onEndReached={() => {
          if (query.hasNextPage && !query.isFetchingNextPage) {
            void query.fetchNextPage();
          }
        }}
        keyboardDismissMode="on-drag"
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={styles.list}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1 },
  header: { paddingTop: 8, paddingBottom: 6, gap: 10 },
  search: { paddingHorizontal: 16 },
  list: { paddingBottom: 24, flexGrow: 1 },
  empty: { paddingTop: 90, paddingHorizontal: 40 },
  words: { textAlign: "center" },
  more: { paddingVertical: 20 },
});
