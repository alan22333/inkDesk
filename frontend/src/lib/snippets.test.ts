import { describe, expect, it } from "vitest";
import {
  filenameOf,
  renderSnippet,
  snippetVars,
  dateStamp,
  timeStamp,
} from "./snippets";

describe("snippet templates", () => {
  it("expands variables and leaves unknown placeholders alone", () => {
    const out = renderSnippet(
      "## {{title}}\n\n日期：{{date}} {{time}}（{{year}}）{{unknown}} {{filename}}",
      {
        title: "Go 泛型入门",
        date: "2025-03-04",
        time: "09:08",
        filename: "go-generics",
      }
    );
    expect(out.text).toBe("## Go 泛型入门\n\n日期：2025-03-04 09:08（2025）{{unknown}} go-generics");
    expect(out.cursor).toBeNull();
  });

  it("records the first cursor marker and removes all of them", () => {
    const out = renderSnippet("第一段{{cursor}}\n\n{{date}} 与 {{ cursor }}", {
      date: "2025-01-02",
    });
    expect(out.text).toBe("第一段\n\n2025-01-02 与 ");
    expect(out.cursor).toBe(3);
    expect(renderSnippet("no marker").cursor).toBeNull();
  });

  it("derives variables from post metadata and falls back to now", () => {
    const vars = snippetVars({
      title: "Hello",
      date: "2024-05-06T07:08:09+08:00",
      path: "source/_posts/hello-world.md",
      now: new Date(2020, 0, 1, 2, 3),
    });
    expect(vars).toEqual({ title: "Hello", date: "2024-05-06", time: "07:08", filename: "hello-world" });
    const fallback = snippetVars({ now: new Date(2020, 0, 2, 3, 4) });
    expect(fallback.date).toBe("2020-01-02");
    expect(fallback.time).toBe("03:04");
    expect(filenameOf("source/_drafts/a.markdown")).toBe("a");
    expect(dateStamp(new Date(2024, 11, 5))).toBe("2024-12-05");
    expect(timeStamp(new Date(2024, 0, 1, 7, 9))).toBe("07:09");
  });
});
