import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { Markdown } from "./Markdown";

describe("Markdown", () => {
  it("renders fenced code blocks", () => {
    render(<Markdown text={"before\n```go\nfmt.Println(1)\n```\nafter"} />);
    expect(screen.getByText("fmt.Println(1)")).toBeTruthy();
    expect(screen.getByText("before")).toBeTruthy();
  });
  it("renders inline code, bold, italic", () => {
    render(<Markdown text={"run `go test` for **all** *pkgs*"} />);
    expect(screen.getByText("go test").tagName).toBe("CODE");
    expect(screen.getByText("all").tagName).toBe("STRONG");
    expect(screen.getByText("pkgs").tagName).toBe("EM");
  });
  it("renders lists and headings", () => {
    render(<Markdown text={"## Title\n- a\n- b"} />);
    expect(screen.getByText("Title").tagName).toBe("H2");
    expect(document.querySelectorAll("li").length).toBe(2);
  });

  it("renders markdown tables", () => {
    const md = "| A | B |\n|---|---|\n| 1 | 2 |\n| 3 | 4 |";
    render(<Markdown text={md} />);
    const tbl = document.querySelector("table.md-table");
    expect(tbl).toBeTruthy();
    expect(tbl?.querySelectorAll("thead th").length).toBe(2);
    expect(tbl?.querySelectorAll("tbody tr").length).toBe(2);
  });
});
