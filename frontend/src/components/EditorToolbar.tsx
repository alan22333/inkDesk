import { useTranslation } from "react-i18next";
import {
  Blocks,
  Bold,
  Code,
  Heading2,
  Heading3,
  Image as ImageIcon,
  Italic,
  Link,
  List,
  ListChecks,
  ListOrdered,
  Quote,
  Sparkles,
  SquareCode,
  Table,
  type LucideIcon,
} from "lucide-react";
import type { EditorView } from "@codemirror/view";

export type MarkdownAction =
  | "h2"
  | "h3"
  | "bold"
  | "italic"
  | "link"
  | "code"
  | "codeblock"
  | "quote"
  | "ul"
  | "ol"
  | "table";

function wrap(view: EditorView, before: string, after: string, placeholder: string) {
  const sel = view.state.selection.main;
  const text = view.state.sliceDoc(sel.from, sel.to);
  const inner = text || placeholder;
  const insert = before + inner + after;
  view.dispatch({
    changes: { from: sel.from, to: sel.to, insert },
    selection: { anchor: sel.from + before.length, head: sel.from + before.length + inner.length },
  });
  view.focus();
}

function prefixLines(view: EditorView, makePrefix: (index: number) => string) {
  const sel = view.state.selection.main;
  const doc = view.state.doc;
  const startLine = doc.lineAt(sel.from);
  let endLine = doc.lineAt(sel.to);
  if (sel.to > sel.from && endLine.from === sel.to && endLine.number > startLine.number) {
    endLine = doc.line(endLine.number - 1);
  }
  const text = doc.sliceString(startLine.from, endLine.to);
  const lines = text.split("\n");
  const changed = lines.map((line, i) => makePrefix(i) + line).join("\n");
  view.dispatch({
    changes: { from: startLine.from, to: endLine.to, insert: changed },
    selection: { anchor: startLine.from, head: startLine.from + changed.length },
  });
  view.focus();
}

export function applyMarkdownAction(view: EditorView, action: MarkdownAction) {
  switch (action) {
    case "bold":
      return wrap(view, "**", "**", "粗体文字");
    case "italic":
      return wrap(view, "*", "*", "斜体文字");
    case "code":
      return wrap(view, "`", "`", "代码");
    case "link":
      return wrap(view, "[", "](https://)", "链接文字");
    case "codeblock": {
      const sel = view.state.selection.main;
      const text = view.state.sliceDoc(sel.from, sel.to);
      const insert = "```\n" + text + "\n```\n";
      view.dispatch({
        changes: { from: sel.from, to: sel.to, insert },
        selection: { anchor: sel.from + 4 + text.length },
      });
      return view.focus();
    }
    case "h2":
      return prefixLines(view, () => "## ");
    case "h3":
      return prefixLines(view, () => "### ");
    case "quote":
      return prefixLines(view, () => "> ");
    case "ul":
      return prefixLines(view, () => "- ");
    case "ol":
      return prefixLines(view, (i) => `${i + 1}. `);
    case "table": {
      const sel = view.state.selection.main;
      const insert = "| 列 1 | 列 2 |\n| --- | --- |\n| 内容 | 内容 |\n";
      view.dispatch({ changes: { from: sel.from, to: sel.to, insert } });
      return view.focus();
    }
  }
}

const GROUPS: { action: MarkdownAction; icon: LucideIcon; key: string }[][] = [
  [
    { action: "h2", icon: Heading2, key: "editor.toolbar.h2" },
    { action: "h3", icon: Heading3, key: "editor.toolbar.h3" },
  ],
  [
    { action: "bold", icon: Bold, key: "editor.toolbar.bold" },
    { action: "italic", icon: Italic, key: "editor.toolbar.italic" },
    { action: "code", icon: Code, key: "editor.toolbar.code" },
    { action: "codeblock", icon: SquareCode, key: "editor.toolbar.codeblock" },
  ],
  [
    { action: "quote", icon: Quote, key: "editor.toolbar.quote" },
    { action: "ul", icon: List, key: "editor.toolbar.ul" },
    { action: "ol", icon: ListOrdered, key: "editor.toolbar.ol" },
    { action: "link", icon: Link, key: "editor.toolbar.link" },
    { action: "table", icon: Table, key: "editor.toolbar.table" },
  ],
];

export function EditorToolbar({
  getView,
  onImageLibrary,
  onTable,
  onLint,
  onFormat,
  onSnippets,
  lintCount = 0,
}: {
  getView: () => EditorView | null;
  onImageLibrary: () => void;
  onTable: () => void;
  onLint: () => void;
  onFormat: () => void;
  onSnippets: () => void;
  lintCount?: number;
}) {
  const { t } = useTranslation();
  const run = (action: MarkdownAction) => {
    const view = getView();
    if (view) applyMarkdownAction(view, action);
  };
  const btn =
    "inline-flex h-7 w-7 items-center justify-center rounded-md text-muted transition-colors hover:bg-hover hover:text-ink";
  return (
    <div className="flex flex-wrap items-center gap-0.5">
      {GROUPS.map((group, gi) => (
        <div key={gi} className="flex items-center gap-0.5">
          {gi > 0 && <span className="mx-1 h-4 w-px bg-line" />}
          {group.map(({ action, icon: Icon, key }) => (
            <button
              key={action}
              type="button"
              className={btn}
              title={t(key)}
              aria-label={t(key)}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => (action === "table" ? onTable() : run(action))}
            >
              <Icon size={15} strokeWidth={1.9} />
            </button>
          ))}
        </div>
      ))}
      <span className="mx-1 h-4 w-px bg-line" />
      <button
        type="button"
        className={btn}
        title={t("editor.toolbar.snippets")}
        aria-label={t("editor.toolbar.snippets")}
        onMouseDown={(e) => e.preventDefault()}
        onClick={onSnippets}
      >
        <Blocks size={15} strokeWidth={1.9} />
      </button>
      <span className="mx-1 h-4 w-px bg-line" />
      <button
        type="button"
        className={btn}
        title={t("editor.toolbar.image")}
        aria-label={t("editor.toolbar.image")}
        onMouseDown={(e) => e.preventDefault()}
        onClick={onImageLibrary}
      >
        <ImageIcon size={15} strokeWidth={1.9} />
      </button>
      <span className="mx-1 h-4 w-px bg-line" />
      <button
        type="button"
        className={`${btn} relative`}
        title={t("editor.toolbar.lint", { n: lintCount })}
        aria-label={t("editor.toolbar.lint", { n: lintCount })}
        onMouseDown={(e) => e.preventDefault()}
        onClick={onLint}
      >
        <ListChecks size={15} strokeWidth={1.9} />
        {lintCount > 0 && (
          <span className="absolute right-1 top-1 h-1.5 w-1.5 rounded-full bg-warn" />
        )}
      </button>
      <button
        type="button"
        className={btn}
        title={t("editor.toolbar.format")}
        aria-label={t("editor.toolbar.format")}
        onMouseDown={(e) => e.preventDefault()}
        onClick={onFormat}
      >
        <Sparkles size={15} strokeWidth={1.9} />
      </button>
    </div>
  );
}
