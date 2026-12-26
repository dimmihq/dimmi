import { Fragment, useMemo } from "react";
import { Platform, Text as Run, ScrollView, StyleSheet, View } from "react-native";

import { type Block, blocksOf, type Inline } from "@/lib/markdown";
import { useOpenLink } from "@/lib/use-open-link";
import { type Size, Text } from "@/ui/text";
import { useColors } from "@/ui/theme";

const mono = Platform.select({ ios: "Menlo", default: "monospace" });

/*
 * Inlines are the runs of a line. Each takes its size and color from the
 * text around it and changes only what sets it apart.
 */
function Inlines({ inlines }: { inlines: Inline[] }) {
  const colors = useColors();
  const openLink = useOpenLink();

  return inlines.map(({ text, bold, italic, strike, code, href }, at) => (
    <Run
      // biome-ignore lint/suspicious/noArrayIndexKey: the words of one message never reorder.
      key={at}
      role={href ? "link" : undefined}
      onPress={href ? () => openLink(href) : undefined}
      style={[
        bold && { fontFamily: "Inter_600SemiBold" },
        italic && { fontStyle: "italic" },
        (strike || href) && { textDecorationLine: strike ? "line-through" : "underline" },
        code && { fontFamily: mono, fontSize: 14, backgroundColor: colors.fill },
      ]}
    >
      {text}
    </Run>
  ));
}

/*
 * MarkdownText draws a message's Markdown with the app's own text.
 */
export function MarkdownText({ source, color = "text", size = 16 }: { source: string; color?: string; size?: Size }) {
  const colors = useColors();
  const blocks = useMemo(() => blocksOf(source), [source]);
  const draw = (block: Block) => {
    switch (block.kind) {
      case "rule":
        return <View style={{ height: StyleSheet.hairlineWidth, backgroundColor: colors.line }} />;
      case "code":
        return (
          <ScrollView horizontal style={[styles.code, { backgroundColor: colors.ground, borderColor: colors.line }]}>
            <Text style={{ fontFamily: mono, fontSize: 13, lineHeight: 19 }}>{block.text}</Text>
          </ScrollView>
        );
      case "item":
        return (
          <View style={[styles.item, { paddingLeft: block.depth * 16 }]}>
            <Text size={size} color={color} style={styles.marker}>
              {block.marker}
            </Text>
            <Text selectable size={size} color={color} style={styles.words}>
              <Inlines inlines={block.inlines} />
            </Text>
          </View>
        );
      case "quote":
        return (
          <View style={[styles.quote, { borderLeftColor: colors.grab }]}>
            <Text selectable size={size} color="text2">
              <Inlines inlines={block.inlines} />
            </Text>
          </View>
        );
      default:
        return (
          <Text selectable size={size} weight={block.kind === "heading" ? 600 : 400} color={color}>
            <Inlines inlines={block.inlines} />
          </Text>
        );
    }
  };

  return (
    <View style={styles.blocks}>
      {blocks.map((block, at) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: the blocks of one message never reorder.
        <Fragment key={at}>{draw(block)}</Fragment>
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  blocks: { gap: 8 },
  item: { flexDirection: "row", gap: 8 },
  marker: { minWidth: 12 },
  words: { flex: 1 },
  quote: { borderLeftWidth: 3, paddingLeft: 10 },
  code: { borderRadius: 8, borderWidth: 1, padding: 10 },
});
