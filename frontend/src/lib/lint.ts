export interface LintIssue {
  line: number; // 1-based
  code: string;
  severity: "warn" | "info";
}

/** Lightweight Markdown lint for the editor; messages are translated by code. */
export function lintMarkdown(text: string): LintIssue[] {
  const issues: LintIssue[] = [];
  const lines = text.split(/\r?\n/);
  let fence: string | null = null;
  let fenceLine = 0;
  let prevHeading = 0;
  let blankRun = 0;
  lines.forEach((line, index) => {
    const n = index + 1;
    const trimmed = line.trim();
    const fenceMatch = /^(\s*)(`{3,}|~{3,})/.exec(line);
    if (fenceMatch) {
      const mark = fenceMatch[2][0];
      if (!fence) {
        fence = mark;
        fenceLine = n;
      } else if (fence === mark) {
        fence = null;
      }
      blankRun = 0;
      return;
    }
    if (fence) return;

    if (/[ \t]+$/.test(line)) issues.push({ line: n, code: "trailingSpace", severity: "info" });
    if (/^\t/.test(line)) issues.push({ line: n, code: "tabIndent", severity: "info" });
    if (/^#+\S/.test(line)) issues.push({ line: n, code: "headingSpace", severity: "warn" });
    const heading = /^(#{1,6})\s/.exec(line);
    if (heading) {
      const level = heading[1].length;
      if (prevHeading > 0 && level > prevHeading + 1) {
        issues.push({ line: n, code: "headingSkip", severity: "warn" });
      }
      prevHeading = level;
      blankRun = 0;
      return;
    }
    if (trimmed !== "" && /^#{1,6}\s/.test(trimmed)) {
      // heading with indentation is unusual but not a separate issue
    }
    if (trimmed === "") {
      blankRun++;
      if (blankRun === 3) issues.push({ line: n, code: "blankLines", severity: "info" });
    } else {
      blankRun = 0;
    }
  });
  if (fence) issues.push({ line: fenceLine, code: "unclosedFence", severity: "warn" });
  if (text.length > 0 && !text.endsWith("\n")) {
    issues.push({ line: lines.length, code: "noFinalNewline", severity: "info" });
  }
  return issues;
}

/** Normalizes common Markdown formatting issues while keeping content intact. */
export function formatMarkdown(text: string): string {
  const lines = text.replace(/\r\n?/g, "\n").split("\n");
  let fence: string | null = null;
  const out: string[] = [];
  let blanks = 0;
  for (let line of lines) {
    const fenceMatch = /^(\s*)(`{3,}|~{3,})/.exec(line);
    if (fenceMatch) {
      const mark = fenceMatch[2][0];
      if (!fence) fence = mark;
      else if (fence === mark) fence = null;
      line = line.replace(/[ \t]+$/, "");
      out.push(line);
      blanks = 0;
      continue;
    }
    if (!fence) {
      line = line.replace(/[ \t]+$/, "").replace(/^\t+/, (m) => "  ".repeat(m.length));
      if (/^#+\S/.test(line)) {
        line = line.replace(/^(#+)/, "$1 ");
      }
    }
    if (line.trim() === "") {
      blanks++;
      if (blanks > 1) continue;
      out.push("");
    } else {
      blanks = 0;
      out.push(line);
    }
  }
  while (out.length > 0 && out[out.length - 1] === "") out.pop();
  return out.join("\n") + "\n";
}
