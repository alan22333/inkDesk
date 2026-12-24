import type { Paths } from "../../bindings/github.com/alan22333/inkdesk/internal/engine/models";
import type { FileChange } from "../../bindings/github.com/alan22333/inkdesk/internal/service/models";

export type FileKind =
  | "new"
  | "modified"
  | "deleted"
  | "renamed"
  | "untracked"
  | "conflict"
  | "typechange"
  | "other";

export function fileKind(f: FileChange): FileKind {
  if (f.untracked) return "untracked";
  const codes = [f.index, f.work];
  if (codes.includes("U")) return "conflict";
  if (codes.includes("R") || codes.includes("C")) return "renamed";
  if (codes.includes("D")) return "deleted";
  if (codes.includes("A")) return "new";
  if (codes.includes("M")) return "modified";
  if (codes.includes("T")) return "typechange";
  return "other";
}

/** Does the working tree have changes that are not in the index yet? */
export function hasUnstaged(f: FileChange): boolean {
  return f.untracked || f.work !== ".";
}

/** Which patch to show: the work-tree diff when there is one, else the index. */
export function diffIsStaged(f: FileChange): boolean {
  return !hasUnstaged(f);
}

function inDir(path: string, dir: string): boolean {
  if (!dir) return false;
  const d = dir.endsWith("/") ? dir : `${dir}/`;
  return path.startsWith(d);
}

export function postTitleFromPath(path: string): string {
  const parts = path.split("/");
  let base = parts.pop() ?? "";
  // A folder page (source/about/index.md) is known by its folder name.
  if (/^index\.(md|markdown)$/i.test(base) && parts.length > 0) {
    base = parts.pop() ?? base;
  }
  return base.replace(/\.(md|markdown)$/i, "");
}

interface Segments {
  newPosts: string[];
  updatedPosts: string[];
  deletedPosts: string[];
  newPages: string[];
  updatedPages: string[];
  deletedPages: string[];
  newOther: string[];
  updatedOther: string[];
  deletedOther: string[];
  siteConfig: boolean;
  theme: boolean;
}

function classify(files: FileChange[], paths: Paths): Segments {
  const s: Segments = {
    newPosts: [],
    updatedPosts: [],
    deletedPosts: [],
    newPages: [],
    updatedPages: [],
    deletedPages: [],
    newOther: [],
    updatedOther: [],
    deletedOther: [],
    siteConfig: false,
    theme: false,
  };
  // Only Markdown files under source/ are pages; images and other assets are not.
  const isPage = (p: string) =>
    /\.(md|markdown)$/i.test(p) &&
    inDir(p, paths.sourceDir) &&
    !inDir(p, paths.posts) &&
    !inDir(p, paths.drafts);
  for (const f of files) {
    const kind = fileKind(f);
    const deleted = kind === "deleted";
    const added = kind === "new" || kind === "untracked";
    if (inDir(f.path, paths.posts) || inDir(f.path, paths.drafts)) {
      if (deleted) s.deletedPosts.push(f.path);
      else if (added) s.newPosts.push(f.path);
      else s.updatedPosts.push(f.path);
    } else if (isPage(f.path)) {
      if (deleted) s.deletedPages.push(f.path);
      else if (added) s.newPages.push(f.path);
      else s.updatedPages.push(f.path);
    } else if (f.path === paths.siteConfig) {
      s.siteConfig = true;
    } else if ((paths.themeConfig && f.path === paths.themeConfig) || inDir(f.path, paths.themeDir)) {
      s.theme = true;
    } else if (deleted) {
      s.deletedOther.push(f.path);
    } else if (added) {
      s.newOther.push(f.path);
    } else {
      s.updatedOther.push(f.path);
    }
  }
  return s;
}

function joinTitles(paths: string[], max: number, lang: string, more: (n: number) => string): string {
  const names = paths.slice(0, max).map(postTitleFromPath);
  const head = names.join(lang === "zh" || lang.startsWith("zh") ? "、" : ", ");
  return paths.length > max ? `${head}${more(paths.length)}` : head;
}

/** Builds a sensible default commit message from the changed files. */
export function suggestCommitMessage(
  files: FileChange[],
  paths: Paths,
  lang: string = "zh"
): string {
  if (files.length === 0) return "";
  const s = classify(files, paths);
  const zh = lang === "zh" || lang.startsWith("zh");
  const parts: string[] = [];
  if (zh) {
    const more = (n: number) => ` 等 ${n} 篇`;
    if (s.newPosts.length) parts.push(`新增文章：${joinTitles(s.newPosts, 3, lang, more)}`);
    if (s.updatedPosts.length) parts.push(`更新文章：${joinTitles(s.updatedPosts, 3, lang, more)}`);
    if (s.deletedPosts.length) parts.push(`删除文章：${joinTitles(s.deletedPosts, 3, lang, more)}`);
    if (s.newPages.length) parts.push(`新增页面：${joinTitles(s.newPages, 3, lang, more)}`);
    if (s.updatedPages.length) parts.push(`更新页面：${joinTitles(s.updatedPages, 3, lang, more)}`);
    if (s.deletedPages.length) parts.push(`删除页面：${joinTitles(s.deletedPages, 3, lang, more)}`);
    if (s.siteConfig) parts.push("更新站点配置");
    if (s.theme) parts.push("更新主题配置");
    const moreFiles = (n: number) => ` 等 ${n} 个文件`;
    if (s.newOther.length) parts.push(`新增文件：${joinTitles(s.newOther, 3, lang, moreFiles)}`);
    if (s.updatedOther.length) parts.push(`更新其他文件：${joinTitles(s.updatedOther, 3, lang, moreFiles)}`);
    if (s.deletedOther.length) parts.push(`删除文件：${joinTitles(s.deletedOther, 3, lang, moreFiles)}`);
    return parts.join("；");
  }
  const more = (n: number) => ` (+${n})`;
  if (s.newPosts.length) parts.push(`Add post: ${joinTitles(s.newPosts, 3, lang, more)}`);
  if (s.updatedPosts.length) parts.push(`Update post: ${joinTitles(s.updatedPosts, 3, lang, more)}`);
  if (s.deletedPosts.length) parts.push(`Delete post: ${joinTitles(s.deletedPosts, 3, lang, more)}`);
  if (s.newPages.length) parts.push(`Add page: ${joinTitles(s.newPages, 3, lang, more)}`);
  if (s.updatedPages.length) parts.push(`Update page: ${joinTitles(s.updatedPages, 3, lang, more)}`);
  if (s.deletedPages.length) parts.push(`Delete page: ${joinTitles(s.deletedPages, 3, lang, more)}`);
  if (s.siteConfig) parts.push("Update site config");
  if (s.theme) parts.push("Update theme config");
  if (s.newOther.length) parts.push(`Add file: ${joinTitles(s.newOther, 3, lang, more)}`);
  if (s.updatedOther.length) parts.push(`Update file: ${joinTitles(s.updatedOther, 3, lang, more)}`);
  if (s.deletedOther.length) parts.push(`Delete file: ${joinTitles(s.deletedOther, 3, lang, more)}`);
  return parts.join("; ");
}

export type DiffLineKind = "add" | "del" | "hunk" | "meta" | "ctx";

export function diffLineKind(line: string): DiffLineKind {
  if (line.startsWith("@@")) return "hunk";
  if (
    line.startsWith("+++") ||
    line.startsWith("---") ||
    line.startsWith("diff ") ||
    line.startsWith("index ") ||
    line.startsWith("new file") ||
    line.startsWith("deleted file") ||
    line.startsWith("old mode") ||
    line.startsWith("new mode") ||
    line.startsWith("similarity") ||
    line.startsWith("rename ") ||
    line.startsWith("Binary files")
  ) {
    return "meta";
  }
  if (line.startsWith("+")) return "add";
  if (line.startsWith("-")) return "del";
  return "ctx";
}

export function shortHash(hash: string): string {
  return hash.slice(0, 7);
}

/** "2025-12-28T14:16:39+08:00" -> "2025-12-28 14:16" */
export function formatCommitDate(iso: string): string {
  if (iso.length >= 16 && iso[10] === "T") {
    return `${iso.slice(0, 10)} ${iso.slice(11, 16)}`;
  }
  return iso;
}
