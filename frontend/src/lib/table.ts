function trimRow(line: string): string | null {
  const t = line.trim();
  if (!t.startsWith("|") || !t.endsWith("|")) return null;
  return t;
}

function splitCells(row: string): string[] {
  const inner = row.trim().replace(/^\|/, "").replace(/\|$/, "");
  return inner.split(/(?<!\\)\|/).map((c) => c.trim().replace(/\\\|/g, "|"));
}

function isSeparator(cells: string[]): boolean {
  return cells.length > 0 && cells.every((c) => /^:?-{2,}:?$/.test(c.replace(/\s/g, "")));
}

export interface TableBlock {
  startLine: number; // 0-based inclusive
  endLine: number; // 0-based inclusive
  rows: string[][];
}

/** Finds a Markdown table around cursorLine (0-based), if any. */
export function findTableAround(lines: string[], cursorLine: number): TableBlock | null {
  if (lines.length === 0 || cursorLine < 0 || cursorLine >= lines.length) return null;
  let start = cursorLine;
  while (start > 0 && trimRow(lines[start - 1]) !== null) start--;
  if (trimRow(lines[start]) === null) {
    // Cursor is not on a table row; scan a small neighbourhood.
    let found = -1;
    for (let d = 1; d <= 2 && found < 0; d++) {
      if (start + d < lines.length && trimRow(lines[start + d]) !== null) {
        let s = start + d;
        while (s > 0 && trimRow(lines[s - 1]) !== null) s--;
        if (s < lines.length && trimRow(lines[s]) !== null) found = s;
      }
    }
    if (found < 0) return null;
    start = found;
  }
  let end = start;
  while (end + 1 < lines.length && trimRow(lines[end + 1]) !== null) end++;
  const rows: string[][] = [];
  for (let i = start; i <= end; i++) {
    const row = trimRow(lines[i]);
    if (row === null) break;
    const cells = splitCells(row);
    if (isSeparator(cells)) continue;
    rows.push(cells);
  }
  if (rows.length === 0) return null;
  const width = Math.max(...rows.map((r) => r.length));
  for (const row of rows) {
    while (row.length < width) row.push("");
  }
  return { startLine: start, endLine: end, rows };
}

function escapeCell(value: string): string {
  return value.replace(/\|/g, "\\|").replace(/\r?\n/g, " ").trim();
}

/** Serializes a grid into a Markdown table. */
export function serializeTable(rows: string[][]): string {
  const width = Math.max(1, ...rows.map((r) => r.length));
  const grid = rows.map((r) => {
    const cells = r.map(escapeCell);
    while (cells.length < width) cells.push("");
    return cells;
  });
  if (grid.length === 0) grid.push(new Array(width).fill(""));
  const line = (cells: string[]) => `| ${cells.join(" | ")} |`;
  const separator = `| ${new Array(width).fill("---").join(" | ")} |`;
  return [line(grid[0]), separator, ...grid.slice(1).map(line)].join("\n");
}
