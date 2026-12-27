import { useQuery } from "@tanstack/react-query";
import { Pressable, ScrollView, StyleSheet } from "react-native";

import { countsQuery, type ListFilter, viewsQuery } from "@/lib/api/inbox";
import { ticketTypesQuery } from "@/lib/api/tickets";
import { Icon } from "@/ui/icon";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";

/*
 * Filter is one entry of the row above the inbox. Tickets lists tickets,
 * every other one conversations.
 */
export interface Filter {
  key: string;
  label: string;
  saved?: boolean;
  count?: string;
  list: ListFilter | null;
}

export const openFilter: Filter = { key: "open", label: "Open", list: { view: "all", status: "open" } };

/*
 * useFilters lists the filters: the ones everybody has, Tickets in a
 * workspace that uses them, and the views the person saved.
 */
export function useFilters(workspace: string): Filter[] {
  const { data: counts } = useQuery(countsQuery(workspace));
  const { data: views } = useQuery(viewsQuery(workspace));
  const { data: types } = useQuery(ticketTypesQuery(workspace));
  const all = counts?.views.all;
  const usesTickets = types?.some((type) => type.archived_at === null) ?? false;

  return [
    { ...openFilter, count: all?.open ? `${all.open}${all.capped ? "+" : ""}` : undefined },
    { key: "mine", label: "Mine", list: { view: "mine", status: "open" } },
    ...(usesTickets ? [{ key: "tickets", label: "Tickets", list: null }] : []),
    ...(views ?? []).map((view) => ({
      key: view.id,
      label: view.name,
      saved: true,
      list: { view: view.id, status: view.status_filter ?? "open", sort: view.sort },
    })),
    { key: "snoozed", label: "Snoozed", list: { view: "all", status: "snoozed", sort: "snoozed_until" } },
    { key: "closed", label: "Closed", list: { view: "all", status: "closed" } },
  ];
}

export function FilterRow({
  filters,
  current,
  onPick,
}: {
  filters: Filter[];
  current: string;
  onPick: (filter: Filter) => void;
}) {
  const colors = useColors();

  return (
    <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.row}>
      {filters.map((filter) => {
        const on = filter.key === current;

        return (
          <Pressable
            key={filter.key}
            role="button"
            accessibilityLabel={filter.count ? `${filter.label}, ${filter.count}` : filter.label}
            accessibilityState={{ selected: on }}
            hitSlop={{ top: 4, bottom: 4 }}
            onPress={() => onPick(filter)}
            style={[styles.filter, on && { backgroundColor: colors.segment, boxShadow: "0 1px 1px rgba(0,0,0,0.05)" }]}
          >
            {filter.saved ? <Icon name="bookmark-line" size={15} color={on ? "text" : "text2"} /> : null}
            <Text size={15} weight={500} color={on ? "text" : "text2"}>
              {filter.label}
            </Text>
            {filter.count ? (
              <Text size={15} weight={500} color="text3">
                {filter.count}
              </Text>
            ) : null}
          </Pressable>
        );
      })}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  row: { paddingHorizontal: 16, paddingVertical: 2, gap: 2 },
  filter: { height: 36, borderRadius: 8, paddingHorizontal: 11, flexDirection: "row", alignItems: "center", gap: 5 },
});
