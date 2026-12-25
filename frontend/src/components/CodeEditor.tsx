import { useEffect, useRef } from "react";
import { EditorState } from "@codemirror/state";
import {
  EditorView,
  drawSelection,
  dropCursor,
  highlightSpecialChars,
  keymap,
  placeholder as cmPlaceholder,
} from "@codemirror/view";
import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { highlightSelectionMatches, searchKeymap } from "@codemirror/search";
import { markdown } from "@codemirror/lang-markdown";
import { yaml } from "@codemirror/lang-yaml";
import { autocompletion, type CompletionContext } from "@codemirror/autocomplete";
import i18n from "../i18n";
import { formatPostLink, matchWikiLinkQuery, type LinkPost } from "../lib/editorLinks";
import { matchesSlashQuery } from "../lib/slash";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { tags as t } from "@lezer/highlight";

const inkHighlight = HighlightStyle.define([
  { tag: t.heading1, fontWeight: "700", color: "var(--ink)" },
  {
    tag: [t.heading2, t.heading3, t.heading4, t.heading5, t.heading6, t.heading],
    fontWeight: "650",
    color: "var(--ink)",
  },
  { tag: t.strong, fontWeight: "700" },
  { tag: t.emphasis, fontStyle: "italic" },
  { tag: t.strikethrough, textDecoration: "line-through", color: "var(--muted)" },
  { tag: [t.link, t.url], color: "var(--accent)" },
  { tag: t.quote, color: "var(--muted)", fontStyle: "italic" },
  { tag: t.monospace, color: "var(--code-attr)" },
  {
    tag: [t.keyword, t.operatorKeyword, t.modifier, t.controlKeyword],
    color: "var(--code-keyword)",
  },
  { tag: [t.string, t.special(t.string)], color: "var(--code-string)" },
  { tag: [t.number, t.bool, t.null], color: "var(--code-number)" },
  {
    tag: [t.comment, t.lineComment, t.blockComment],
    color: "var(--code-comment)",
    fontStyle: "italic",
  },
  { tag: [t.propertyName, t.attributeName, t.labelName], color: "var(--code-attr)" },
  { tag: [t.typeName, t.className, t.namespace], color: "var(--code-title)" },
  { tag: [t.meta, t.punctuation, t.contentSeparator], color: "var(--muted)" },
  { tag: [t.processingInstruction, t.content], color: "var(--ink)" },
]);

function slashCompletions(context: CompletionContext) {
  const line = context.state.doc.lineAt(context.pos);
  const before = line.text.slice(0, context.pos - line.from);
  const match = /^\s*\/([^\s]*)$/.exec(before);
  if (!match) return null;
  const from = context.pos - match[1].length - 1;
  const insert = (text: string, offset = text.length) => (view: EditorView, _c: unknown, f: number, t: number) => {
    view.dispatch({
      changes: { from: f, to: t, insert: text },
      selection: { anchor: f + offset },
    });
  };
  const commands = [
    { label: i18n.t("slash.h2"), aliases: ["h2", "heading", "title"], apply: insert("## ") },
    { label: i18n.t("slash.h3"), aliases: ["h3", "heading", "title"], apply: insert("### ") },
    {
      label: i18n.t("slash.task"),
      aliases: ["task", "todo", "checkbox"],
      apply: insert("- [ ] "),
    },
    { label: i18n.t("slash.quote"), aliases: ["quote", "blockquote"], apply: insert("> ") },
    { label: i18n.t("slash.ul"), aliases: ["ul", "bullet", "list"], apply: insert("- ") },
    {
      label: i18n.t("slash.ol"),
      aliases: ["ol", "ordered", "numbered", "list"],
      apply: insert("1. "),
    },
    {
      label: i18n.t("slash.codeblock"),
      aliases: ["code", "codeblock", "fence"],
      apply: insert("```\n\n```", 4),
    },
    {
      label: i18n.t("slash.table"),
      aliases: ["table"],
      apply: insert("| 列 1 | 列 2 |\n| --- | --- |\n| 内容 | 内容 |"),
    },
    {
      label: i18n.t("slash.image"),
      aliases: ["image", "img", "picture"],
      apply: insert("![alt](url)", 2),
    },
    {
      label: i18n.t("slash.divider"),
      aliases: ["divider", "hr", "separator"],
      apply: insert("\n---\n"),
    },
  ];
  const options = commands
    .filter((c) => matchesSlashQuery(c.label, c.aliases, match[1]))
    .map((c) => ({ label: c.label, apply: c.apply }));
  if (options.length === 0) return null;
  return {
    from,
    // Options are filtered above, including English aliases, so CodeMirror's
    // built-in label filter stays off to keep our command order. The query
    // check makes any further typing re-run this source with the new query.
    filter: false,
    validFor: (text: string) => text === "/" + match[1],
    options,
  };
}

/** `[[` opens a picker that replaces the typed query with a Markdown link to another post. */
function linkCompletions(getTargets: () => LinkPost[]) {
  return (context: CompletionContext) => {
    const line = context.state.doc.lineAt(context.pos);
    const before = line.text.slice(0, context.pos - line.from);
    const match = matchWikiLinkQuery(before);
    if (!match) return null;
    const query = match.query.trim().toLowerCase();
    const from = context.pos - match.query.length;
    const targets = getTargets()
      .filter((t) => t.url || t.path)
      .map((t) => ({
        target: t,
        label: t.title || t.path,
        detail: t.url || t.path,
        hay: `${t.title ?? ""} ${t.path} ${t.url ?? ""}`.toLowerCase(),
      }))
      .filter((x) => !query || x.hay.includes(query))
      .slice(0, 40);
    if (targets.length === 0) return null;
    return {
      from,
      filter: false,
      // Invalidate on every edit so the source re-runs with the new query
      // (the target list is filtered by title, path and URL above).
      validFor: (text: string) => text === match.query,
      options: targets.map(({ target, label, detail }) => ({
        label,
        detail,
        apply: (view: EditorView, _c: unknown, f: number, to: number) => {
          const text = formatPostLink(label, target.url || target.path);
          const start = f - 2; // include the typed "[["
          view.dispatch({
            changes: { from: start, to, insert: text },
            selection: { anchor: start + text.length },
          });
        },
      })),
    };
  };
}

interface CodeEditorProps {
  /** Initial document. Remount the component (key) to load a different document. */
  doc: string;
  lang: "markdown" | "yaml";
  readOnly?: boolean;
  onChange?: (value: string) => void;
  /** Receives the view when mounted and null when it is being destroyed. */
  onReady?: (view: EditorView | null) => void;
  placeholder?: string;
  autoFocus?: boolean;
  className?: string;
  /** Posts/pages offered by the `[[` internal-link picker. */
  linkTargets?: LinkPost[];
}

export function CodeEditor({
  doc,
  lang,
  readOnly = false,
  onChange,
  onReady,
  placeholder,
  autoFocus,
  className,
  linkTargets,
}: CodeEditorProps) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const onChangeRef = useRef(onChange);
  onChangeRef.current = onChange;
  const onReadyRef = useRef(onReady);
  onReadyRef.current = onReady;
  const linkTargetsRef = useRef<LinkPost[]>(linkTargets ?? []);
  linkTargetsRef.current = linkTargets ?? [];

  useEffect(() => {
    const host = hostRef.current;
    if (!host) return;
    const extensions = [
      lang === "markdown" ? markdown() : yaml(),
      ...(lang === "markdown"
        ? [
            autocompletion({
              override: [slashCompletions, linkCompletions(() => linkTargetsRef.current)],
            }),
          ]
        : []),
      history(),
      drawSelection(),
      dropCursor(),
      highlightSpecialChars(),
      highlightSelectionMatches(),
      EditorView.lineWrapping,
      EditorState.readOnly.of(readOnly),
      EditorView.editable.of(!readOnly),
      EditorView.contentAttributes.of({ spellcheck: "false" }),
      keymap.of([...defaultKeymap, ...historyKeymap, ...searchKeymap, indentWithTab]),
      syntaxHighlighting(inkHighlight),
      EditorView.updateListener.of((u) => {
        if (u.docChanged) onChangeRef.current?.(u.state.doc.toString());
      }),
      ...(placeholder ? [cmPlaceholder(placeholder)] : []),
    ];
    const view = new EditorView({
      state: EditorState.create({ doc, extensions }),
      parent: host,
    });
    onReadyRef.current?.(view);
    if (autoFocus) view.focus();
    return () => {
      onReadyRef.current?.(null);
      view.destroy();
    };
    // `doc` is intentionally read once: parents remount with a key to swap documents.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [lang, readOnly]);

  return <div ref={hostRef} className={`h-full min-h-0 overflow-hidden ${className ?? ""}`} />;
}
