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

interface CodeEditorProps {
  /** Initial document. Remount the component (key) to load a different document. */
  doc: string;
  lang: "markdown" | "yaml";
  readOnly?: boolean;
  onChange?: (value: string) => void;
  onReady?: (view: EditorView) => void;
  placeholder?: string;
  autoFocus?: boolean;
  className?: string;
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
}: CodeEditorProps) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const onChangeRef = useRef(onChange);
  onChangeRef.current = onChange;
  const onReadyRef = useRef(onReady);
  onReadyRef.current = onReady;

  useEffect(() => {
    const host = hostRef.current;
    if (!host) return;
    const extensions = [
      lang === "markdown" ? markdown() : yaml(),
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
      view.destroy();
    };
    // `doc` is intentionally read once: parents remount with a key to swap documents.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [lang, readOnly]);

  return <div ref={hostRef} className={`h-full min-h-0 overflow-hidden ${className ?? ""}`} />;
}
